// Módulo de arremessos: um ou dois mapas com seleção sincronizada.
import { h, clique, btFiltros, api, qs, est, fmt, sinal, nomeTemp, opcoes, segs, campo, numero, vivo, trocar, tabela, tabSimples, nums, dataBR, relogio, eq, falhar, marcar, avisar, FASES } from './nucleo.js';
import { quadra, legendaQuadra, MODOS, ZONAS } from './quadra.js';
import { menuImagem, cor, quadro, mistura } from './graf.js';

const dif = v => typeof v === 'number' ? h('span', { class: v > 0 ? 'bom' : v < 0 ? 'ruim' : '' }, sinal(v) + ' p.p.') : '–';
export const colZonas = tot => [
  { k: 'zona', r: 'Região' }, { k: 'c', r: 'Acertos', n: 1, f: v => fmt(v, 0) }, { k: 't', r: 'Tentativas', n: 1, f: v => fmt(v, 0) },
  { k: 'freq', r: 'Frequência', n: 1, v: l => tot ? l.t / tot * 100 : l.freq, f: v => fmt(v) + '%', d: 'Shot Diet: parcela de todas as tentativas do atleta nestes filtros.' },
  { k: 'fg', r: 'FG% real', n: 1, f: v => fmt(v) }, { k: 'xfg', r: 'FG% esperado', n: 1, f: v => fmt(v), d: 'Média das probabilidades estimadas para cada tentativa, sem usar o resultado do lance nem os arremessos do próprio atleta.' },
  { k: 'dif', r: 'Diferença', n: 1, t: dif, d: 'Shot Making: FG% real menos FG% esperado, em pontos percentuais.' },
  { k: 'pares', r: 'Média da posição', n: 1, f: (v, l) => l.paresT ? fmt(v) + '%' : 'Sem referência', d: 'Cestas somadas dos pares da posição ÷ tentativas somadas, sem o próprio atleta.' },
  { k: 'paresT', r: 'Amostra dos pares', n: 1, f: v => fmt(v, 0) }, { k: 'ppt', r: 'Pts/tent.', n: 1, f: v => fmt(v, 2) },
  { k: 'ajustado', r: 'FG% ajustado', n: 1, f: v => fmt(v), d: 'Taxa do atleta combinada com 25 tentativas equivalentes na taxa dos pares. Evita conclusões com poucas tentativas.' },
  { k: 'pequena', r: 'Cobertura', v: l => l.pequena ? 'Amostra pequena' : 'Suficiente' }];

export function moduloArremessos(pid, nome, anos, op = {}) {
  const f = { pos: '', per: 0, tipo: '', placar: '', dmin: '', dmax: '' };
  let modo = op.modo || 'zonas', sel = null, B = op.ano2 ?? null, dados = [];
  const areaF = h('div.linha.fim.flt'), areaM = h('div', { class: B ? 'g2' : 'g2' }), areaS = h('div', { style: 'display:grid;gap:14px;grid-template-columns:minmax(0,1fr)' }), leg = h('div');
  const pedirA = (ano, s) => {
    const x = { ano, ...f, per: f.per || '', ...(s?.zona ? { zona: s.zona } : {}), ...(s?.ret ? { ret: s.ret.join(',') } : {}) };
    if (ano !== est.ctx.ano) Object.assign(x, { corte: '', ...(est.ctx.periodo === 'datas' ? { periodo: 'tudo', de: '', ate: '' } : {}) });
    return api(`jogador/${pid}/arremessos?` + qs(x));
  };
  const nSel = () => sel?.zona ? sel.zona : sel?.ret ? 'Retângulo selecionado' : 'Todas as regiões';
  function filtros() {
    const d = dados[0]; const muda = (k, c = v => v) => v => { f[k] = c(v); carregar(); };
    const n = Object.values(f).filter(v => v !== '' && v !== 0).length + (B ? 1 : 0) + (sel ? 1 : 0);
    trocar(areaF, btFiltros(n, areaF), campo('Referência', opcoes((d.posicoes || []).map(p => [p, p]), f.pos || d.posicao, muda('pos'))), campo('Período', opcoes([[0, 'Todos'], [1, '1º quarto'], [2, '2º quarto'], [3, '3º quarto'], [4, '4º quarto'], [5, 'Prorrogação']], f.per, muda('per', Number))),
      campo('Finalização', opcoes([['', 'Todas'], ...[...new Set([...(d.tipos || []), f.tipo])].filter(Boolean).map(t => [t, t])], f.tipo, muda('tipo'))), campo('Placar', opcoes([['', 'Qualquer'], ['perdendo', 'Perdendo'], ['empatado', 'Empatado'], ['vencendo', 'Vencendo'], ['clutch', 'Decisivo (5 pts, 5 min finais)']], f.placar, muda('placar'))),
      campo('Distância em pés', h('span.linha', { style: 'gap:4px' }, numero(f.dmin, muda('dmin', v => v ?? ''), { min: 0, max: 90, style: 'width:62px', 'aria-label': 'Distância mínima' }), 'a', numero(f.dmax, muda('dmax', v => v ?? ''), { min: 0, max: 90, style: 'width:62px', 'aria-label': 'Distância máxima' }))),
      campo('Comparar com', opcoes([['', 'Nenhuma temporada'], ...anos.filter(a => a !== est.ctx.ano).reverse().map(a => [a, nomeTemp(a)])], B ?? '', v => { B = v ? +v : null; carregar(); })),
      campo('Região', opcoes([['', 'Todas'], ...ZONAS.map(z => [z, z])], sel?.zona || '', v => escolher(v ? { zona: v } : null))));
  }
  const mapa = (d, claro) => quadra({ pontos: d.pontos, zonas: d.zonas, modo, sel, claro, titulo: claro ? `${nome}, ${nomeTemp(d.ano)}` : null, aoSelecionar: claro ? null : escolher });
  function mapas() {
    trocar(areaM, dados.map(d => h('div', { style: 'display:grid;gap:8px;align-content:start;max-width:760px' }, h('div.linha', h('h3', nomeTemp(d.ano)), h('span.fraco', `${fmt(d.total.t, 0)} tentativas`), h('span.esp'), menuImagem(() => mapa(d, true), `arremessos-${pid}-${d.ano}`)), d.total.t ? mapa(d) : h('p.vazio', 'Nenhuma tentativa com estes filtros.'))), dados.length === 1 && resumo(dados[0]));
    trocar(leg, legendaQuadra(modo));
  }
  const cards = d => nums([['FG% real', fmt(d.total.fg) + '%', `${d.total.c} de ${d.total.t}`], ['FG% esperado', fmt(d.total.xfg) + '%'], ['Shot Making', sinal(d.shotMaking) + ' p.p.', 'real menos esperado'], ['Shot Quality', fmt(d.shotQuality, 2), 'pontos esperados por tentativa'], ['Pontos por tentativa', fmt(d.total.ppt, 2)], ['Média da posição', d.total.paresT ? fmt(d.total.pares) + '%' : 'Sem referência', `${d.posicao}, ${fmt(d.total.paresT, 0)} tentativas de ${d.nPares} atletas`]]);
  function resumo(d) {
    return h('div', { style: 'display:grid;gap:12px;align-content:start' }, cards(d), h('p.nota', `Referência: ${d.posicao} em ${nomeTemp(d.ano)}, mesma fase (${d.posOrigem}), sem ${nome}.`), d.semLocal ? h('p.nota', `${d.semLocal} tentativa(s) sem coordenada não aparecem nos pontos e hexágonos.`) : null,
      quadro({ tipo: 'barras', larg: 620, alt: 290, titulo: 'Shot Diet', barras: d.zonas.filter(z => z.t).sort((a, b) => b.t - a.t).map(z => ({ r: z.zona, v: z.freq, dica: [z.zona, `${fmt(z.freq)}% das tentativas do atleta`, `${fmt(z.paresFreq)}% nos pares`] })), fv: v => fmt(v) + '%' }, { semMenu: true }), h('details', h('summary', 'Como o acerto esperado é calculado'), h('p.nota', d.metodo + ' A distância do marcador não faz parte da fonte, então arremessos livres e contestados não são separados.')));
  }
  async function amostra() {
    const n = ++amostra.n, ds = sel ? await Promise.all(dados.map(d => pedirA(d.ano, sel).then(x => ({ ...x, ano: d.ano })))) : dados; if (n !== amostra.n) return;
    const T = ds.map((d, i) => ({ d, tot: dados[i].total.t }));
    trocar(areaS, h('div.linha', h('h3', nSel()), sel && h('button.bt', { onclick: () => escolher(null) }, 'Limpar seleção'), !sel && h('span.fraco', clique() + ' em uma região ou arraste um retângulo no mapa para filtrar.')),
      ds.length > 1 && tabSimples([{ k: 'ano', r: 'Temporada' }, ...colZonas().filter(c => c.k !== 'zona')], T.map(({ d, tot }) => ({ ...d.total, ano: nomeTemp(d.ano), freq: tot ? d.total.t / tot * 100 : null })), {}),
      T.map(({ d, tot }) => h('div', { style: 'display:grid;gap:8px;grid-template-columns:minmax(0,1fr)' }, ds.length > 1 && h('h3', nomeTemp(d.ano)), sel?.ret && nums([['FG% real', fmt(d.total.fg) + '%', `${d.total.c} de ${d.total.t}`], ['FG% esperado', fmt(d.total.xfg) + '%'], ['Shot Making', sinal(d.shotMaking) + ' p.p.'], ['Média da posição', d.total.paresT ? fmt(d.total.pares) + '%' : 'Sem referência', 'mesmo retângulo']]), tabela({ id: 'zonas', colunas: colZonas(tot), linhas: d.zonas.filter(z => z.t || !sel) }))),
      h('details', { open: !!sel && !op.semLances }, h('summary', `Lances da amostra (${fmt(ds.reduce((s, d) => s + d.pontos.length, 0), 0)})`), lances(ds)));
    op.aoSelecionar?.(ds, sel);
  }
  amostra.n = 0;
  function escolher(s) { sel = s; mapas(); filtros(); amostra().catch(falhar); }
  const e = vivo(async () => {
    dados = await Promise.all([est.ctx.ano, ...(B ? [B] : [])].map(a => pedirA(a).then(d => ({ ...d, ano: a }))));
    filtros(); mapas(); amostra().catch(falhar);
    return [areaF, h('div.linha', segs(MODOS, modo, m => { modo = m; mapas(); }, 'Tipo de mapa'), leg), areaM, areaS];
  });
  const carregar = () => e.ir(); carregar(); e.dados = () => ({ dados, sel, f, modo }); return e;
}
export function lances(ds) {
  return tabela({ id: 'lances-arr', alto: '420px', linhas: ds.flatMap(d => d.pontos), colunas: [{ k: 'data', r: 'Data', t: (v, l) => h('a', { href: '#/jogo/' + l.jogo }, dataBR(v)) }, { k: 'adv', r: 'Adversário', v: l => eq(l.adv).sigla || String(l.adv) }, { k: 'per', r: 'Período', n: 1 }, { k: 'rel', r: 'Relógio', n: 1, f: relogio }, { k: 'zona', r: 'Região' }, { k: 'fin', r: 'Finalização' }, { k: 'dist', r: 'Pés', n: 1 }, { k: 'val', r: 'Valor', n: 1 }, { k: 'marg', r: 'Placar', n: 1, f: v => sinal(v, 0), d: 'Vantagem da equipe do atleta antes do arremesso.' }, { k: 'xp', r: 'Chance esperada', n: 1, v: l => l.xp === null ? null : l.xp * 100, f: v => fmt(v) + '%' }, { k: 'made', r: 'Resultado', v: l => l.made ? 'Convertido' : 'Errado' }], ordem: ['data', 'd'] });
}
export { dif };
