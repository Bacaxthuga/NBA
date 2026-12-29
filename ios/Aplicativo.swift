import Network
import UIKit
import WebKit

/// Janela única do Quadra NBA no iPhone: mostra a interface local e faz a ponte com o sistema.
@main
final class Aplicativo: UIResponder, UIApplicationDelegate {
    var window: UIWindow?
    private let rede = NWPathMonitor()

    func application(_ a: UIApplication, didFinishLaunchingWithOptions o: [UIApplication.LaunchOptionsKey: Any]?) -> Bool {
        let j = UIWindow(frame: UIScreen.main.bounds)
        j.rootViewController = Tela()
        j.makeKeyAndVisible()
        window = j
        rede.pathUpdateHandler = { QuadraRede($0.isExpensive || $0.isConstrained ? 1 : 0) }
        rede.start(queue: .global(qos: .utility))
        return true
    }
    func applicationDidEnterBackground(_ a: UIApplication) { QuadraTela(0) }
    func applicationWillEnterForeground(_ a: UIApplication) { QuadraTela(1) }
}

final class Tela: UIViewController, WKNavigationDelegate, WKUIDelegate {
    private let petroleo = UIColor(red: 0x0b / 255, green: 0x4a / 255, blue: 0x50 / 255, alpha: 1)
    private var web: WKWebView?
    private var base = ""
    private var escuro = false
    private var saida: URL { FileManager.default.temporaryDirectory.appendingPathComponent("exportados", isDirectory: true) }

    override var preferredStatusBarStyle: UIStatusBarStyle { web == nil || escuro ? .lightContent : .darkContent }

    override func viewDidLoad() {
        super.viewDidLoad()
        view.backgroundColor = petroleo
        let espera = UIActivityIndicatorView(style: .large)
        espera.color = .white
        espera.center = view.center
        espera.autoresizingMask = [.flexibleTopMargin, .flexibleBottomMargin, .flexibleLeftMargin, .flexibleRightMargin]
        espera.startAnimating()
        view.addSubview(espera)
        let saida = self.saida.path
        DispatchQueue.global(qos: .userInitiated).async {
            let r = Self.abrir(saida: saida)
            DispatchQueue.main.async {
                espera.removeFromSuperview()
                if r.hasPrefix("ERRO: ") { self.falhar(String(r.dropFirst(6))) } else { self.montar(r) }
            }
        }
    }

    private static func abrir(saida: String) -> String {
        do {
            var p = try FileManager.default.url(for: .applicationSupportDirectory, in: .userDomainMask, appropriateFor: nil, create: true)
                .appendingPathComponent("QuadraNBA", isDirectory: true)
            try FileManager.default.createDirectory(at: p, withIntermediateDirectories: true)
            let dados = p.appendingPathComponent("Dados", isDirectory: true)
            try FileManager.default.createDirectory(at: dados, withIntermediateDirectories: true)
            p = dados // as temporadas podem ser baixadas de novo, então não vão para a cópia do iCloud
            var v = URLResourceValues()
            v.isExcludedFromBackup = true
            try p.setResourceValues(v)
            let temporadas = Bundle.main.path(forResource: "temporadas", ofType: "zip") ?? ""
            guard let c = QuadraIniciar(copia(temporadas), copia(dados.deletingLastPathComponent().path), copia(saida), copia(TimeZone.current.identifier)) else { return "ERRO: o motor não respondeu." }
            defer { free(c) }
            return String(cString: c)
        } catch {
            return "ERRO: " + error.localizedDescription
        }
    }
    /// O motor é aberto uma vez por processo, então estes poucos textos podem ficar na memória.
    private static func copia(_ s: String) -> UnsafeMutablePointer<CChar>? { strdup(s) }

    private func falhar(_ motivo: String) {
        let t = UITextView(frame: view.bounds.insetBy(dx: 24, dy: 80))
        t.autoresizingMask = [.flexibleWidth, .flexibleHeight]
        t.backgroundColor = .clear
        t.textColor = .white
        t.font = .preferredFont(forTextStyle: .body)
        t.isEditable = false
        t.text = "O Quadra NBA não abriu.\n\n" + motivo
        view.addSubview(t)
    }

    private func montar(_ u: String) {
        guard let url = URL(string: u) else { return falhar("Endereço local inválido.") }
        base = u
        let c = WKWebViewConfiguration()
        c.allowsInlineMediaPlayback = true
        c.mediaTypesRequiringUserActionForPlayback = []
        // A página chama a ponte e espera a resposta na hora; prompt() é o único caminho síncrono no WebKit.
        let ponte = """
        window.QuadraCelular = {
          guardar: n => window.prompt('quadra:guardar', n) || '',
          compartilhar: n => { window.prompt('quadra:guardar', n); },
          manter: e => { window.prompt('quadra:manter', e ? '1' : '0'); },
          tema: e => { window.prompt('quadra:tema', e ? '1' : '0'); }
        };
        """
        c.userContentController.addUserScript(WKUserScript(source: ponte, injectionTime: .atDocumentStart, forMainFrameOnly: true))
        let w = WKWebView(frame: view.bounds, configuration: c)
        w.autoresizingMask = [.flexibleWidth, .flexibleHeight]
        w.backgroundColor = petroleo
        w.isOpaque = false
        w.scrollView.bounces = false
        w.scrollView.contentInsetAdjustmentBehavior = .never // a página já respeita as bordas seguras
        w.allowsBackForwardNavigationGestures = true
        w.navigationDelegate = self
        w.uiDelegate = self
        view.addSubview(w)
        web = w
        setNeedsStatusBarAppearanceUpdate()
        // QUADRA_ROTA abre direto em uma página; só quem inicia o aplicativo pelo Xcode ou pelo simulador consegue definir.
        let rota = ProcessInfo.processInfo.environment["QUADRA_ROTA"] ?? ""
        w.load(URLRequest(url: rota.isEmpty ? url : URL(string: u + "#/" + rota) ?? url))
    }

    // Só a interface local abre aqui. Outros endereços vão para o navegador.
    func webView(_ w: WKWebView, decidePolicyFor a: WKNavigationAction, decisionHandler d: @escaping (WKNavigationActionPolicy) -> Void) {
        guard let u = a.request.url else { return d(.cancel) }
        if u.absoluteString.hasPrefix(base) || u.scheme == "about" || u.scheme == "blob" { return d(.allow) }
        if u.scheme == "https", a.navigationType == .linkActivated { UIApplication.shared.open(u) }
        d(.cancel)
    }
    func webView(_ w: WKWebView, createWebViewWith c: WKWebViewConfiguration, for a: WKNavigationAction, windowFeatures f: WKWindowFeatures) -> WKWebView? {
        if let u = a.request.url, u.scheme == "https" { UIApplication.shared.open(u) }
        return nil
    }
    // O sistema encerra a página quando falta memória; o motor continua, então basta recarregar.
    func webViewWebContentProcessDidTerminate(_ w: WKWebView) { w.reload() }

    func webView(_ w: WKWebView, runJavaScriptTextInputPanelWithPrompt p: String, defaultText t: String?, initiatedByFrame f: WKFrameInfo, completionHandler r: @escaping (String?) -> Void) {
        guard f.isMainFrame, f.request.url?.absoluteString.hasPrefix(base) == true else { return r(nil) }
        switch p {
        case "quadra:guardar": r(compartilhar(t ?? ""))
        case "quadra:manter": UIApplication.shared.isIdleTimerDisabled = t == "1"; r("")
        case "quadra:tema": pintar(t == "1"); r("")
        default: r(nil)
        }
    }
    func webView(_ w: WKWebView, runJavaScriptConfirmPanelWithMessage m: String, initiatedByFrame f: WKFrameInfo, completionHandler r: @escaping (Bool) -> Void) {
        let a = UIAlertController(title: nil, message: m, preferredStyle: .alert)
        a.addAction(UIAlertAction(title: "Cancelar", style: .cancel) { _ in r(false) })
        a.addAction(UIAlertAction(title: "Continuar", style: .default) { _ in r(true) })
        present(a, animated: true)
    }

    /// Abre a folha de compartilhamento com o arquivo exportado. Devolve vazio ou o motivo da falha.
    private func compartilhar(_ nome: String) -> String {
        let f = saida.appendingPathComponent((nome as NSString).lastPathComponent)
        guard FileManager.default.fileExists(atPath: f.path) else { return "O arquivo exportado não foi encontrado." }
        let v = UIActivityViewController(activityItems: [f], applicationActivities: nil)
        v.popoverPresentationController?.sourceView = view
        v.popoverPresentationController?.sourceRect = CGRect(x: view.bounds.midX, y: view.bounds.maxY - 60, width: 1, height: 1)
        present(v, animated: true)
        return ""
    }

    private func pintar(_ e: Bool) {
        escuro = e
        view.backgroundColor = e ? UIColor(red: 0x11 / 255, green: 0x33 / 255, blue: 0x38 / 255, alpha: 1) : .white
        // Daqui em diante, um trecho ainda não desenhado aparece na cor da página, não na cor de abertura.
        web?.backgroundColor = e ? UIColor(red: 0x0a / 255, green: 0x25 / 255, blue: 0x29 / 255, alpha: 1) : UIColor(red: 0xee / 255, green: 0xf4 / 255, blue: 0xf3 / 255, alpha: 1)
        web?.isOpaque = true
        setNeedsStatusBarAppearanceUpdate()
    }
}
