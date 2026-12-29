// Python isolado: sem acesso à página, à API local ou à rede depois de carregado.
import { loadPyodide } from './pyodide/pyodide.mjs';
let py;
const pronto = (async () => {
  py = await loadPyodide({ indexURL: new URL('./pyodide/', self.location.href).href });
  const neg = () => { throw new Error('O Python do caderno não tem acesso à rede.'); };
for (const [k, v] of [['fetch', neg], ...['XMLHttpRequest', 'WebSocket', 'EventSource', 'WebTransport', 'importScripts', 'indexedDB', 'caches', 'BroadcastChannel', 'Worker', 'SharedWorker'].map(k => [k, undefined])]) { for (let o = self; o; o = Object.getPrototypeOf(o)) if (o === self || Object.hasOwn(o, k)) Object.defineProperty(o, k, { value: v, writable: false, configurable: false }); }
  py.runPython(`
import json, io, sys, statistics, math
class Tabela(list):
    """Lista de registros (dicionários)."""
    @property
    def colunas(self): return list(self[0]) if self else []
    def coluna(self, k): return [r.get(k) for r in self]
    def onde(self, f): return Tabela(r for r in self if f(r))
    def ordenar(self, k, maior=True): return Tabela(sorted((r for r in self if r.get(k) is not None), key=lambda r: r[k], reverse=maior))
    def topo(self, n=10): return Tabela(self[:n])
    def media(self, k):
        v=[x for x in self.coluna(k) if isinstance(x,(int,float))]; return sum(v)/len(v) if v else None
def _saida(v):
    if isinstance(v,(list,tuple)) and v and all(isinstance(r,dict) for r in v):
        c=[]
        for r in v[:1000]:
            for k in r:
                if k not in c: c.append(k)
        return json.dumps({"colunas":[str(k) for k in c],"linhas":[[r.get(k) if isinstance(r.get(k),(int,float,str,bool,type(None))) else str(r.get(k)) for k in c] for r in v[:1000]]},default=str)
    return None if v is None else json.dumps({"texto":repr(v)})
`);
})();
// Depois de uma falha fatal o interpretador não responde mais, e o erro às vezes só aparece como promessa rejeitada.
function parou() {
  try { if (!py || py.runPython('1') === 1) return false; } catch { /* não responde mais */ }
  self.postMessage({ tipo: 'erro', fatal: true, erro: 'O Python parou por uma falha interna, como recursão sem fim ou falta de memória, e foi reiniciado. As variáveis foram perdidas; execute as células de novo.' }); return true;
}
self.addEventListener('unhandledrejection', () => { parou(); });
self.onmessage = async e => {
  const { tipo, codigo, dados } = e.data;
  try {
    await pronto;
    if (tipo === 'dados') { for (const [k, v] of Object.entries(dados)) { py.globals.set('_j', JSON.stringify(v)); py.runPython(`globals()[${JSON.stringify(k)}]=Tabela(json.loads(_j)); del _j`); } self.postMessage({ tipo: 'dados' }); return; }
    let out = ''; const w = s => { if (out.length < 200000) out += s + '\n'; }; py.setStdout({ batched: w }); py.setStderr({ batched: w });
    const r = await py.runPythonAsync(codigo); py.globals.set('_r', r ?? undefined); const s = py.runPython('_saida(_r)'); if (r?.destroy) r.destroy();
    self.postMessage({ tipo: 'fim', texto: out, valor: s ? JSON.parse(s) : null });
  } catch (x) { if (parou()) return; const m = String(x.message || x).split('\n').slice(-4).join('\n'); self.postMessage({ tipo: 'erro', erro: py ? m : 'O Python não iniciou neste aparelho. Tente de novo; se continuar, atualize o Android System WebView na Play Store ou o WebView2 no Windows. Detalhe: ' + m }); }
};
self.postMessage({ tipo: 'inicio' });
