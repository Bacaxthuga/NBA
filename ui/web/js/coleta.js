import { h, api, est, fmt, dataBR, quando, trocar, avisar, confirmar, tabela, maq } from './nucleo.js';
import { render, topo, contexto } from './app.js';

/* Coleta pedida pela pessoa. Fica fora da página para continuar enquanto ela usa outras telas. */
let coleta = null, recado = null, mostrar = () => {};
export const faltam = () => est.info.temporadas.filter(t => !t.instalada);
export async function coletar(ts) {
  if (coleta) return;
  const ctl = new AbortController(), c = coleta = { ts, n: 0, texto: '', parar: () => { c.parando = true; ctl.abort(); mostrar(); } }; let prontas = 0;
  recado = null; window.QuadraCelular?.manter?.(true); mostrar(true);
  const rel = setInterval(async () => { try { c.texto = (await api('tarefas')).progresso.find(x => x.tarefa === 'temporada')?.texto || ''; if (coleta === c) mostrar(); } catch { /* vale o resultado do pedido principal */ } }, 2500);
  try {
    for (const t of ts) {
      c.n++; c.texto = ''; mostrar();
      const r = await api(`temporadas/${t.ano}/baixar`, { metodo: 'POST', sinal: ctl.signal }); prontas++; recado = [r.mensagem];
      est.info = await api('estado'); est.temp = null; topo(); mostrar(true);
    }
    c.bem = true; if (ts.length > 1) recado = [`${prontas} temporadas baixadas.`];
  } catch (e) { recado = c.parando ? [`Coleta interrompida. ${prontas ? prontas + (prontas > 1 ? ' temporadas ficaram prontas.' : ' temporada ficou pronta.') : 'Nenhuma temporada foi trocada.'}`] : [`${ts[c.n - 1].nome}. ${e.message}`, '.ruim']; }
  clearInterval(rel); window.QuadraCelular?.manter?.(false); coleta = null;
  const espera = document.querySelector('.falta-temporada');
  if (/^#\/tarefas/.test(location.hash) || espera && c.bem) render(true); else if (espera) mostrar(); else avisar(recado[0], !!recado[1]);
}
const aviso = () => h('p' + (recado[1] || ''), { style: 'overflow-wrap:anywhere' }, recado[0]);
function avanco() {
  const c = coleta, t = c.ts[Math.max(0, c.n - 1)];
  return h('div.linha', h('p', { style: 'flex:1 1 260px' }, h('b', t.nome + (c.ts.length > 1 ? `, ${c.n} de ${c.ts.length}` : '')), '. ' + (c.parando ? 'Parando' : c.texto || 'Preparando') + '. Deixe o aplicativo aberto até terminar.'), !c.parando && h('button.bt', { onclick: c.parar }, 'Parar'));
}
/* Trecho da história coberto pelos resumos: o pacote leve do celular traz os das temporadas que ficaram de fora. */
export function alcance() {
  const ts = est.info.temporadas.filter(t => t.ano <= est.ctx.ano), n = ts.filter(t => t.resumo || t.instalada).length;
  return n === ts.length ? 'De 1996–97 até a temporada escolhida no topo' : `Só ${n} das ${ts.length} temporadas desde 1996–97, porque as outras não estão neste ${maq()}`;
}
/* Tela mostrada quando o recorte aponta para uma temporada que não está neste aparelho. */
export function faltaTemporada(t, titulo, ...antes) {
  const corpo = h('div', { role: 'status', style: 'display:grid;gap:14px;justify-items:start' }), inst = est.info.temporadas.filter(x => x.instalada), perto = inst.toSorted((a, b) => Math.abs(a.ano - t.ano) - Math.abs(b.ano - t.ano))[0];
  mostrar = () => trocar(corpo, coleta ? avanco() : [recado && aviso(), h('p', 'O download tem cerca de 30 MB e leva menos de um minuto em uma boa conexão. Depois disso, a temporada abre sem internet.'),
    h('div.linha', h('button.bt.p', { onclick: () => coletar([t]) }, `Baixar ${t.nome}`), perto && !titulo && h('button.bt', { onclick: () => contexto({ ano: perto.ano, corte: '' }) }, `Ver ${perto.nome}`), h('a.bt.n', { href: '#/tarefas' }, 'Todas as temporadas'))]);
  if (!coleta) recado = null; mostrar();
  return h('div.pag.falta-temporada', h('h1', titulo || `${t.nome} não está neste ${maq()}`), antes, corpo);
}
export function cobertura() {
  const faixa = h('div', { role: 'status' }), corpo = h('div');
  const todas = async () => { const f = faltam(); if (await confirmar(`Baixar ${f.length} temporadas`, `São cerca de ${fmt(f.length * 30, 0)} MB de download e ${fmt(f.length * 12, 0)} MB guardados no fim. Prefira o Wi-Fi. Dá para usar as outras telas enquanto isso, com o aplicativo aberto, e para parar quando quiser.`, 'Baixar')) coletar(f); };
  mostrar = inteiro => {
    trocar(faixa, coleta ? avanco() : [recado && aviso(), faltam().length > 1 && h('p', h('button.bt', { onclick: todas }, `Baixar as ${faltam().length} que faltam`))]);
    if (inteiro) trocar(corpo, tabela({ id: 'temporadas', alto: '460px', linhas: est.info.temporadas, colunas: [{ k: 'nome', r: 'Temporada' }, { k: 'dadosAte', r: 'Dados até', f: v => dataBR(v) }, { k: 'jogos', r: 'Jogos', n: 1, v: l => l.linhas?.jogos ?? null, f: v => fmt(v, 0) }, { k: 'arremessos', r: 'Arremessos', n: 1, v: l => l.linhas?.arremessos ?? null, f: v => fmt(v, 0) }, { k: 'posses', r: 'Posses', n: 1, v: l => l.linhas?.posses ?? null, f: v => fmt(v, 0) }, { k: 'lesoes', r: 'Boletins', n: 1, v: l => l.linhas?.lesoes ?? null, f: v => v ? fmt(v, 0) : 'Sem cobertura' }, { k: 'confrontos', r: 'Confrontos', n: 1, v: l => l.linhas?.confrontos ?? null, f: v => v ? fmt(v, 0) : 'Sem cobertura' }, { k: 'avisos', r: 'Avisos da conferência', larg: 1, v: l => (l.avisos || []).join('; ') || (l.instalada ? 'Nenhum' : '') }, { k: 'geradoEm', r: 'Coletada em', f: quando }, { k: 'ac', r: 'Ação', v: l => l.instalada ? 'Atualizar' : 'Baixar', t: (v, l) => h('button.bt.n', { disabled: !!coleta, onclick: () => coletar([l]) }, v) }] }));
  }; mostrar(true);
  return [faixa, corpo];
}
