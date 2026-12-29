package br.quadranba.app;

import android.app.Activity;
import android.content.ActivityNotFoundException;
import android.content.ContentResolver;
import android.content.ContentValues;
import android.content.Intent;
import android.graphics.Color;
import android.graphics.Insets;
import android.net.ConnectivityManager;
import android.net.Network;
import android.net.NetworkCapabilities;
import android.net.Uri;
import android.os.Build;
import android.os.Bundle;
import android.os.Environment;
import android.provider.MediaStore;
import android.view.Gravity;
import android.view.View;
import android.view.WindowInsets;
import android.view.WindowInsetsController;
import android.webkit.JavascriptInterface;
import android.webkit.MimeTypeMap;
import android.webkit.RenderProcessGoneDetail;
import android.webkit.ValueCallback;
import android.webkit.WebChromeClient;
import android.webkit.WebResourceRequest;
import android.webkit.WebSettings;
import android.webkit.WebView;
import android.webkit.WebViewClient;
import android.widget.FrameLayout;
import android.widget.ProgressBar;
import android.widget.TextView;
import java.io.File;
import java.io.FileInputStream;
import java.io.InputStream;
import java.io.OutputStream;
import java.util.HashMap;
import java.util.Map;
import java.util.TimeZone;

/** Janela única: mostra a interface local e faz a ponte com o Android. */
public final class Tela extends Activity {
    private static final int ESCOLHER = 1;
    private FrameLayout raiz;
    private WebView web;
    private String base;
    private ValueCallback<Uri[]> espera;
    private boolean medida;
    private boolean fora;
    private volatile boolean pronto; // a biblioteca nativa já foi carregada, fora da linha principal
    private ConnectivityManager redes;
    private ConnectivityManager.NetworkCallback aviso;
    private final Map<String, Uri> salvos = new HashMap<>();

    @Override protected void onCreate(Bundle b) {
        super.onCreate(b);
        raiz = new FrameLayout(this);
        raiz.setBackgroundColor(getColor(R.color.petroleo));
        raiz.setOnApplyWindowInsetsListener((v, i) -> {
            if (Build.VERSION.SDK_INT >= 30) {
                Insets s = i.getInsets(WindowInsets.Type.systemBars() | WindowInsets.Type.displayCutout() | WindowInsets.Type.ime());
                v.setPadding(s.left, s.top, s.right, s.bottom);
                return WindowInsets.CONSUMED;
            }
            v.setPadding(i.getSystemWindowInsetLeft(), i.getSystemWindowInsetTop(), i.getSystemWindowInsetRight(), i.getSystemWindowInsetBottom());
            return i.consumeSystemWindowInsets();
        });
        setContentView(raiz);
        mostrar(new ProgressBar(this), FrameLayout.LayoutParams.WRAP_CONTENT);
        vigiarRede();
        new Thread(this::abrir, "abertura").start();
    }

    private void mostrar(View v, int largura) {
        raiz.removeAllViews();
        raiz.addView(v, new FrameLayout.LayoutParams(largura, largura, Gravity.CENTER));
    }

    private void abrir() {
        String r;
        try {
            File saida = new File(getCacheDir(), "exportados");
            r = Nucleo.iniciar(getPackageCodePath(), getFilesDir().getPath(), saida.getPath(), TimeZone.getDefault().getID());
            pronto = true;
            informar();
        } catch (Throwable e) {
            r = "ERRO: " + e.getMessage();
        }
        final String u = r;
        runOnUiThread(() -> { if (u.startsWith("ERRO: ")) falhar(u.substring(6)); else montar(u); });
    }

    private void falhar(String motivo) {
        TextView t = new TextView(this);
        t.setText("O Quadra NBA não abriu.\n\n" + motivo);
        t.setTextColor(Color.WHITE);
        t.setTextSize(16);
        t.setPadding(48, 48, 48, 48);
        t.setTextIsSelectable(true);
        mostrar(t, FrameLayout.LayoutParams.WRAP_CONTENT);
    }

    private void montar(String u) {
        base = u;
        WebView.setWebContentsDebuggingEnabled((getApplicationInfo().flags & android.content.pm.ApplicationInfo.FLAG_DEBUGGABLE) != 0);
        web = new WebView(this);
        web.setBackgroundColor(getColor(R.color.petroleo));
        WebSettings c = web.getSettings();
        c.setJavaScriptEnabled(true);
        c.setDomStorageEnabled(true);
        c.setAllowFileAccess(false);
        c.setAllowContentAccess(false);
        c.setTextZoom(100);
        c.setMediaPlaybackRequiresUserGesture(false);
        web.addJavascriptInterface(new Ponte(), "QuadraCelular"); // só esta página, local, é carregada aqui
        web.setWebViewClient(new WebViewClient() {
            @Override public boolean shouldOverrideUrlLoading(WebView v, WebResourceRequest p) {
                if (p.getUrl().toString().startsWith(base)) return false;
                abrirFora(p.getUrl());
                return true;
            }
            @Override public boolean onRenderProcessGone(WebView v, RenderProcessGoneDetail d) {
                raiz.removeAllViews();
                v.destroy();
                montar(base);
                return true;
            }
        });
        web.setWebChromeClient(new WebChromeClient() {
            private View cheia;
            private CustomViewCallback fim;
            @Override public boolean onShowFileChooser(WebView v, ValueCallback<Uri[]> f, FileChooserParams p) {
                if (espera != null) espera.onReceiveValue(null);
                espera = f;
                Intent i = new Intent(Intent.ACTION_OPEN_DOCUMENT).addCategory(Intent.CATEGORY_OPENABLE).setType("*/*");
                try { startActivityForResult(i, ESCOLHER); } catch (ActivityNotFoundException e) { espera = null; return false; }
                return true;
            }
            @Override public void onShowCustomView(View v, CustomViewCallback f) { cheia = v; fim = f; web.setVisibility(View.GONE); raiz.addView(v); }
            @Override public void onHideCustomView() { if (cheia != null) { raiz.removeView(cheia); cheia = null; web.setVisibility(View.VISIBLE); fim.onCustomViewHidden(); } }
        });
        mostrar(web, FrameLayout.LayoutParams.MATCH_PARENT);
        web.loadUrl(base);
    }

    private void abrirFora(Uri u) {
        if (!"https".equals(u.getScheme())) return;
        try { startActivity(new Intent(Intent.ACTION_VIEW, u)); } catch (ActivityNotFoundException ignorado) { }
    }

    @Override protected void onActivityResult(int q, int r, Intent d) {
        super.onActivityResult(q, r, d);
        if (q != ESCOLHER || espera == null) return;
        espera.onReceiveValue(r == RESULT_OK && d != null && d.getData() != null ? new Uri[] { d.getData() } : null);
        espera = null;
    }

    /** Voltar fecha o que estiver aberto ou volta uma tela; no início, sai do aplicativo. */
    @Override public void onBackPressed() {
        if (web == null) { moveTaskToBack(true); return; }
        web.evaluateJavascript("!!(window.quadraVoltar&&quadraVoltar())", s -> {
            if (!"true".equals(s)) moveTaskToBack(true);
        });
    }

    private void vigiarRede() {
        redes = getSystemService(ConnectivityManager.class);
        medida = redes.isActiveNetworkMetered();
        informar();
        aviso = new ConnectivityManager.NetworkCallback() {
            @Override public void onCapabilitiesChanged(Network n, NetworkCapabilities c) {
                medida = !c.hasCapability(NetworkCapabilities.NET_CAPABILITY_NOT_METERED);
                informar();
            }
        };
        redes.registerDefaultNetworkCallback(aviso);
    }

    private void informar() { if (pronto) Nucleo.situacao(medida, fora); }

    @Override protected void onStart() { super.onStart(); fora = false; informar(); if (web != null) web.onResume(); }
    @Override protected void onStop() { fora = true; informar(); if (web != null) web.onPause(); super.onStop(); }
    @Override protected void onDestroy() { if (aviso != null) redes.unregisterNetworkCallback(aviso); if (web != null) web.destroy(); super.onDestroy(); }

    /** O que a página pode pedir ao Android. */
    private final class Ponte {
        /** Copia para Downloads um arquivo que o motor acabou de exportar. Devolve vazio ou o motivo da falha. */
        @JavascriptInterface public String guardar(String nome) {
            File f = new File(new File(getCacheDir(), "exportados"), new File(nome).getName());
            ContentResolver r = getContentResolver();
            ContentValues v = new ContentValues();
            v.put(MediaStore.MediaColumns.DISPLAY_NAME, f.getName());
            v.put(MediaStore.MediaColumns.MIME_TYPE, tipo(f.getName()));
            v.put(MediaStore.MediaColumns.RELATIVE_PATH, Environment.DIRECTORY_DOWNLOADS);
            v.put(MediaStore.MediaColumns.IS_PENDING, 1);
            Uri u = null;
            try {
                u = r.insert(MediaStore.Downloads.EXTERNAL_CONTENT_URI, v);
                if (u == null) return "O Android não liberou a pasta Downloads.";
                try (InputStream e = new FileInputStream(f); OutputStream s = r.openOutputStream(u)) {
                    byte[] b = new byte[1 << 16];
                    for (int n; (n = e.read(b)) > 0; ) s.write(b, 0, n);
                }
                v.clear();
                v.put(MediaStore.MediaColumns.IS_PENDING, 0);
                r.update(u, v, null, null);
                salvos.put(nome, u);
                f.delete();
                return "";
            } catch (Exception e) {
                if (u != null) r.delete(u, null, null);
                return "Não foi possível salvar em Downloads.";
            }
        }

        @JavascriptInterface public void compartilhar(String nome) {
            Uri u = salvos.get(nome);
            if (u == null) return;
            Intent i = new Intent(Intent.ACTION_SEND).setType(tipo(nome)).putExtra(Intent.EXTRA_STREAM, u).addFlags(Intent.FLAG_GRANT_READ_URI_PERMISSION);
            runOnUiThread(() -> startActivity(Intent.createChooser(i, nome)));
        }

        /** Abre de novo do zero, para concluir uma restauração. */
        @JavascriptInterface public void reiniciar() {
            startActivity(Intent.makeRestartActivityTask(getComponentName()));
            Runtime.getRuntime().exit(0);
        }

        /** Mantém a tela acesa durante uma coleta longa. */
        @JavascriptInterface public void manter(boolean acesa) { runOnUiThread(() -> { if (web != null) web.setKeepScreenOn(acesa); }); }

        /** Acompanha o tema da página nas barras do sistema. */
        @JavascriptInterface public void tema(boolean escuro) {
            runOnUiThread(() -> {
                int cor = escuro ? Color.rgb(0x11, 0x33, 0x38) : Color.WHITE;
                raiz.setBackgroundColor(cor);
                if (web != null) web.setBackgroundColor(escuro ? Color.rgb(0x0a, 0x25, 0x29) : Color.rgb(0xee, 0xf4, 0xf3));
                getWindow().setStatusBarColor(cor);
                getWindow().setNavigationBarColor(cor);
                View d = getWindow().getDecorView();
                if (Build.VERSION.SDK_INT >= 30) {
                    int m = WindowInsetsController.APPEARANCE_LIGHT_STATUS_BARS | WindowInsetsController.APPEARANCE_LIGHT_NAVIGATION_BARS;
                    WindowInsetsController c = d.getWindowInsetsController();
                    if (c != null) c.setSystemBarsAppearance(escuro ? 0 : m, m);
                } else {
                    d.setSystemUiVisibility(escuro ? 0 : View.SYSTEM_UI_FLAG_LIGHT_STATUS_BAR | View.SYSTEM_UI_FLAG_LIGHT_NAVIGATION_BAR);
                }
            });
        }

        private String tipo(String nome) {
            String t = MimeTypeMap.getSingleton().getMimeTypeFromExtension(nome.substring(nome.lastIndexOf('.') + 1).toLowerCase());
            return t != null ? t : "application/octet-stream";
        }
    }
}
