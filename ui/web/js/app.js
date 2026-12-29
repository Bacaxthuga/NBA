import { faltaTemporada } from './coleta.js';
import { $, h, por, trocar, api, est, qs, pref, salvarPref, nomeTemp, FASES, PERIODOS, opcoes, segs, buscador, falhar, avisar, janela, menu, pedirTexto, docs, salvarDoc, apagarDoc, novoId, iniciarDicas, carga, confirmar, dataBR, campo, ErroApi, esquecerAtletas } from './nucleo.js';
import { dicaEm } from './graf.js';

export const STUDIO = [['boletim', 'Boletim', 'Destaques, triplos-duplos, máximas, movimentações e lesões do dia.'], ['perfis', 'Perfis e encaixe', 'Arquétipos, percentis e o que falta em cada elenco.'], ['trajetorias', 'Trajetórias', 'Comparáveis históricos e projeção de cinco temporadas.'], ['zonas', 'Zonas livres', 'A mesma região da quadra em duas temporadas.'], ['projecoes', 'Projeções', 'Distribuições individuais e conferência com os resultados.'], ['plano', 'Plano de jogo', 'O ataque de uma equipe contra a defesa da outra.'], ['rotacao', 'Rotação ideal', 'Cinco atletas em cada um dos 16 blocos de três minutos.'], ['tecnicos', 'Técnicos', 'Rotação, banco, trocas e saldo após pedidos de tempo.'], ['arbitragem', 'Arbitragem', 'Faltas, lances livres e pontos por árbitro.'], ['propostas', 'Propostas', 'Simule trocas com salários e escolhas.'], ['draft', 'Draft', 'Turmas históricas, reclassificação e seus prospectos.'], ['recordes', 'Recordes', 'Maiores marcas por temporada e na carreira.'], ['premios', 'Prêmios', 'Corridas estimadas e vencedores oficiais.'], ['eras', 'Entre eras', 'Quanto cada temporada se afastou da média da época.'], ['franquia', 'Franquia', 'Universos simulados que você administra.'], ['video', 'Sala de vídeo', 'Dois vídeos sincronizados, desenho e marcações.'], ['perguntar', 'Perguntar', 'Rankings respondidos em português.'], ['caderno', 'Caderno SQL e Python', 'Consultas DuckDB e Python isolado.'], ['integracoes', 'Dados e integrações', 'API local, exportações, Power BI e outras ligas.']];
const P = (m, f) => async (...a) => (await import(m))[f](...a);
const ROTAS = {
  inicio: P('./pg_inicio.js', 'inicio'), painel: P('./pg_inicio.js', 'painel'), jogador: P('./pg_jogador.js', 'jogador'), equipe: P('./pg_equipe.js', 'equipe'), equipes: P('./pg_equipe.js', 'equipes'), classificacao: P('./pg_equipe.js', 'classificacao'), calendario: P('./pg_equipe.js', 'calendario'), confrontos: P('./pg_equipe.js', 'confrontos'), historico: P('./pg_equipe.js', 'historico'),
  estatisticas: P('./pg_estat.js', 'estatisticas'), arremessos: P('./pg_estat.js', 'arremessos'), formacoes: P('./pg_estat.js', 'formacoes'), defesa: P('./pg_estat.js', 'defesa'), jogo: P('./pg_jogo.js', 'jogo'), aovivo: P('./pg_jogo.js', 'aovivo'),
  jogadas: P('./pg_avanc.js', 'jogadas'), lesoes: P('./pg_prev.js', 'lesoes'), previsoes: P('./pg_prev.js', 'previsoes'), simulacao: P('./pg_prev.js', 'simulacao'), laboratorio: P('./pg_prev.js', 'laboratorio'), graficos: P('./pg_graf.js', 'graficos'), relatorios: P('./pg_graf.js', 'relatorios'), tarefas: P('./pg_dados.js', 'tarefas'), ajustes: P('./pg_dados.js', 'ajustes'), sobre: P('./pg_sobre.js', 'sobre'),
  studio: async (o) => o.id ? (await import(['franquia', 'video', 'caderno'].includes(o.id) ? `./st_${o.id}.js` : './st_geral.js'))[o.id](o) : (await import('./st_geral.js')).indice(o),
};
const ic = { inicio: 'M3 9l7-6 7 6v8H3z', painel: 'M10 3l2.2 4.6 5 .7-3.6 3.5.9 5L10 14.4 5.5 16.8l.9-5L2.8 8.3l5-.7z', studio: 'M3 17V9m5 8V3m5 14v-6m4 6V6', aovivo: 'M10 10h.01M6 6a6 6 0 0 0 0 8m8-8a6 6 0 0 1 0 8M3 3a10 10 0 0 0 0 14M17 3a10 10 0 0 1 0 14', calendario: 'M3 5h14v12H3zM3 9h14M7 3v4m6-4v4', classificacao: 'M3 5h14M3 10h10M3 15h6', equipes: 'M10 2l7 3v5c0 4-3 7-7 8-4-1-7-4-7-8V5z', estatisticas: 'M3 3h14v14H3zM3 8h14M8 3v14', arremessos: 'M3 3v5a7 7 0 0 0 14 0V3M7 3v7h6V3', formacoes: 'M10 4h.01M4 9h.01M16 9h.01M6 16h.01M14 16h.01', defesa: 'M4 10V5m3 5V3m3 7V3m3 7V4M4 10l2 7h8l3-9', confrontos: 'M3 6h11l-3-3m6 11H6l3 3', historico: 'M6 3h8v5a4 4 0 0 1-8 0zM10 12v5m-4 0h8M6 5H3c0 3 1 4 3 4m8-4h3c0 3-1 4-3 4', jogadas: 'M4 16a2 2 0 1 0 0-.1M6 15c5-1 1-8 6-9m-2-2 3 2-2 3M15 13l3 3m0-3-3 3', lesoes: 'M8 3h4v5h5v4h-5v5H8v-5H3V8h5z', previsoes: 'M3 14l4-5 4 3 6-8m-4 0h4v4', simulacao: 'M3 3h4v4H3zm0 10h4v4H3zM7 5h4v10H7m4-5h6', laboratorio: 'M8 3h4m-3 0v5l-5 8h12l-5-8V3', graficos: 'M3 17h14M6 13h.01M9 7h.01M13 10h.01M16 4h.01', relatorios: 'M5 2h7l3 3v13H5zM8 9h4m-4 4h4', tarefas: 'M3 5l1.500 1.500L7 4m-4 8l1.500 1.500L7 11m3-5h7m-7 7h7', sobre: 'M10 2a8 8 0 1 0 0 16 8 8 0 0 0 0-16M10 9v5M10 6h.01', ajustes: 'M3 6h8m4 0h2M3 14h2m4 0h8M13 4v4M7 12v4' };
const MENU = [['Principal', [['inicio', 'Início'], ['painel', 'Meu painel'], ['studio', 'Analytics Studio']]], ['Liga', [['aovivo', 'Ao vivo'], ['calendario', 'Jogos e resultados'], ['classificacao', 'Classificação'], ['equipes', 'Equipes'], ['estatisticas', 'Estatísticas e líderes'], ['confrontos', 'Confronto direto'], ['historico', 'Prêmios e campeões']]], ['Análise', [['arremessos', 'Arremessos'], ['formacoes', 'Formações'], ['defesa', 'Defesa'], ['jogadas', 'Jogadas e rastreamento'], ['lesoes', 'Lesões'], ['previsoes', 'Previsões'], ['simulacao', 'Simulação da temporada'], ['laboratorio', 'Laboratório de modelos']]], ['Ferramentas', [['graficos', 'Gráficos'], ['relatorios', 'Relatórios'], ['tarefas', 'Tarefas e dados'], ['ajustes', 'Ajustes'], ['sobre', 'Sobre']]]];

function menuLateral() {
  const it = ([r, t], c) => h('a.it', { href: '#/' + r, 'data-r': r, title: t }, c === undefined && h('svg', { width: 20, height: 20, viewBox: '0 0 20 20', fill: 'none', stroke: 'currentColor', 'stroke-width': 1.8, 'stroke-linecap': 'round', 'stroke-linejoin': 'round', 'aria-hidden': 'true' }, h('path', { d: ic[r] })), h('span.rot', { style: c === undefined ? null : 'padding-left:30px;font-size:.94rem' }, t));
  trocar($('#lateral'), h('a.marca', { href: '#/inicio' }, h('img', { src: 'icone.svg', alt: '' }), h('span.rot', 'Quadra NBA')), MENU.map(([g, l]) => [h('h2', g), l.map(i => {
    if (i[0] !== 'studio') return it(i);
    const sub = h('div.rot', { id: 'sub-studio', hidden: !(pref('studioAberto', false) || rotaDe().r === 'studio') }, STUDIO.map(s => it(['studio/' + s[0], s[1]], 1)));
    const b = h('button.rot', { id: 'bt-studio', style: 'border:0;background:none;color:inherit;padding:4px 8px;cursor:pointer;margin-left:auto', 'aria-label': 'Mostrar as 19 seções', 'aria-expanded': String(!sub.hidden), 'aria-controls': 'sub-studio', onclick: () => { sub.hidden = !sub.hidden; b.setAttribute('aria-expanded', !sub.hidden); b.textContent = sub.hidden ? '▸' : '▾'; salvarPref('studioAberto', !sub.hidden); } }, sub.hidden ? '▸' : '▾');
    return [h('div', { style: 'display:flex;align-items:center' }, por(it(i), []), b), sub];
  })]));
}
/* Celular: menu em gaveta, atalhos embaixo e recorte em uma folha */
export const celular = matchMedia('(max-width:700px),(max-width:1000px) and (max-height:500px)');
let voltarFoco = null;
export function gaveta(qual) { // 'menu', 'recorte' ou nada, que fecha
  const b = document.body, tinha = b.dataset.gaveta; if (qual && !tinha) voltarFoco = document.activeElement;
  qual ? b.dataset.gaveta = qual : delete b.dataset.gaveta;
  for (const s of ['#conteudo', '#baixo', '#abas']) $(s).inert = !!qual; $('#lateral').inert = celular.matches && qual !== 'menu';
  document.querySelectorAll('[data-abre]').forEach(x => x.setAttribute('aria-expanded', x.dataset.abre === qual));
  if (qual === 'menu') ($('#lateral [aria-current]') || $('#lateral a'))?.focus({ preventScroll: true }); else if (qual === 'recorte') $('#recorte select')?.focus({ preventScroll: true }); else if (tinha) voltarFoco?.isConnected && voltarFoco.focus({ preventScroll: true });
}
function menuBaixo() {
  const l = [['inicio', 'Início'], ['aovivo', 'Ao vivo'], ['calendario', 'Jogos'], ['estatisticas', 'Líderes']];
  const sv = d => h('svg', { width: 22, height: 22, viewBox: '0 0 20 20', fill: 'none', stroke: 'currentColor', 'stroke-width': 1.7, 'stroke-linecap': 'round', 'stroke-linejoin': 'round', 'aria-hidden': 'true' }, h('path', { d }));
  trocar($('#baixo'), l.map(([r, t]) => h('a', { href: '#/' + r, 'data-r': r }, sv(ic[r]), t)), h('button', { 'data-abre': 'menu', 'aria-expanded': 'false', onclick: () => gaveta('menu') }, sv('M3 5h14M3 10h14M3 15h14'), 'Menu'));
  document.body.append(h('div', { id: 'veu', onclick: () => gaveta() }));
  celular.addEventListener('change', () => gaveta()); gaveta();
}
/* O botão Voltar do celular fecha primeiro o que estiver aberto. Devolve se fechou algo. */
window.quadraVoltar = () => {
  const d = [...document.querySelectorAll('dialog[open]')].at(-1), m = $('.menu'); if (d) { d.close(); return true; } if (m) { document.dispatchEvent(new KeyboardEvent('keydown', { key: 'Escape' })); m.remove(); return true; }
  if (document.body.dataset.gaveta) { gaveta(); return true; }
  if (/^(#\/(inicio)?)?$/.test(location.hash)) return false; // na tela inicial, o sistema decide (no celular, sai do aplicativo)
  if ((window.navigation?.currentEntry?.index ?? history.length - 1) > 0) history.back(); else location.replace('#/inicio');
  return true;
};
export function recolher() { document.body.classList.toggle('recolhido'); salvarPref('recolhido', document.body.classList.contains('recolhido')); }

/* Barra superior */
let barra = {};
export function topo() {
  const c = est.ctx, inst = est.info.temporadas;
  const muda = x => { Object.assign(est.ctx, x); contexto(); }, limpa = () => muda({ fase: 'RS', periodo: 'tudo', base: 'time', de: '', ate: '', corte: '' });
  barra.ano = opcoes(inst.map(t => [t.ano, t.nome + (t.instalada ? '' : ' (não baixada)')]), c.ano, v => muda({ ano: +v, corte: '', ...(c.periodo === 'datas' ? { periodo: 'tudo', de: '', ate: '' } : {}) }), { 'aria-label': 'Temporada', title: 'Temporada' });
  for (const o of barra.ano.options) o.disabled = !!barra.so && !barra.so.includes(+o.value);
  const datas = h('span.linha', { hidden: c.periodo !== 'datas' }, ['de', 'ate'].map(k => h('input', { type: 'date', value: c[k], 'aria-label': k === 'de' ? 'Início do período' : 'Fim do período', onchange: e => muda({ [k]: e.target.value }) })));
  const base = h('span', { hidden: !/^u\d/.test(c.periodo) }, segs({ time: 'da equipe', jogador: 'do atleta' }, c.base || 'time', v => muda({ base: v }), 'Contagem dos últimos jogos'));
  base.title = 'Da equipe: os últimos jogos do time, mesmo sem o atleta. Do atleta: as últimas partidas em que ele atuou.';
  const achar = buscador(q => api('busca?q=' + encodeURIComponent(q) + '&' + qs()), x => { if (x.tipo === 'jogo') location.hash = '#/jogo/' + x.id; else if (x.tipo === 'equipe') location.hash = '#/equipe/' + x.id; else location.hash = '#/jogador/' + x.id; }, { ph: 'Buscar atleta, equipe ou jogo (Ctrl + K)', limpar: true, at: { id: 'busca-global' } });
  if (celular.matches) achar.querySelector('input').placeholder = 'Buscar';
  achar.classList.add('busca');
  trocar($('#topo'), h('button.bt.n', { onclick: recolher, 'aria-label': 'Recolher ou abrir o menu (Alt + B)', title: 'Alt + B', id: 'bt-menu' }, '☰'), achar,
    h('button.bt', { id: 'bt-recorte', 'data-abre': 'recorte', 'aria-expanded': String(document.body.dataset.gaveta === 'recorte'), 'aria-label': 'Recorte dos dados: ' + descFiltro(c), class: c.fase !== 'RS' || c.periodo !== 'tudo' || c.corte ? 'on' : '', onclick: () => gaveta(document.body.dataset.gaveta === 'recorte' ? '' : 'recorte') }, nomeTemp(c.ano)),
    h('div', { id: 'recorte' }, h('header.rm', h('h2', 'Recorte dos dados'), h('button.bt.n', { onclick: () => gaveta(), 'aria-label': 'Fechar recorte' }, '✕')), h('span.rm', 'Temporada'), barra.ano,
    h('span.rm', 'Fase'), opcoes(FASES, c.fase, v => muda({ fase: v }), { 'aria-label': 'Fase' }), h('span.rm', 'Período'), opcoes(PERIODOS, c.periodo, v => muda({ periodo: v }), { 'aria-label': 'Período' }), base, datas,
    h('label.linha', { style: 'gap:6px', 'data-dica': 'Data de corte: nada posterior a ela aparece nem entra nos cálculos.' }, h('span.fraco.rcorte', 'Corte'), h('span.rm', 'Data de corte'), h('input', { type: 'date', value: c.corte, max: '2030-12-31', onchange: e => muda({ corte: e.target.value }) }), c.corte && h('button.bt.n', { onclick: () => muda({ corte: '' }), 'aria-label': 'Remover data de corte' }, '✕')),
    h('p.rm.nota', 'Vale para todas as telas. Com data de corte, nada posterior a ela aparece nem entra nos cálculos.'), h('div.linha.rm', h('button.bt', { onclick: () => { gaveta(); salvarFiltro(); } }, 'Salvar combinação'), h('button.bt', { onclick: () => { gaveta(); abrirFiltros(); } }, 'Abrir combinações'), h('button.bt', { onclick: limpa }, 'Limpar'), h('button.bt.p', { onclick: () => gaveta() }, 'Ver resultados'))),
    menu('Filtros', () => [{ r: 'Salvar combinação atual', f: salvarFiltro }, { r: 'Abrir combinações salvas', f: abrirFiltros }, { r: 'Limpar filtros', f: limpa }], { c: 'n topo-filtros' }), h('span.esp'),
    menu('Mais', CEL() ? [{ r: document.documentElement.dataset.tema === 'escuro' ? 'Usar tema claro' : 'Usar tema escuro', f: () => tema(document.documentElement.dataset.tema === 'escuro' ? 'claro' : 'escuro') }, { r: 'Ajustes', f: () => { location.hash = '#/ajustes'; } }, { r: 'Sobre o Quadra NBA', f: () => { location.hash = '#/sobre'; } }] : [{ r: document.documentElement.dataset.tema === 'escuro' ? 'Usar tema claro' : 'Usar tema escuro', f: () => tema(document.documentElement.dataset.tema === 'escuro' ? 'claro' : 'escuro') }, { r: 'Tela cheia (F11)', f: cheia }, { r: 'Atalhos do teclado (?)', f: atalhos }, { r: 'Sobre o Quadra NBA', f: () => { location.hash = '#/sobre'; } }, { r: 'Encerrar Quadra (Ctrl + Q)', f: encerrar }], { c: 'n' }));
}
const descFiltro = c => `${nomeTemp(c.ano)}, ${FASES[c.fase].toLowerCase()}, ${PERIODOS[c.periodo].toLowerCase()}${c.periodo === 'datas' ? ` de ${dataBR(c.de)} a ${dataBR(c.ate)}` : ''}${/^u/.test(c.periodo) ? (c.base === 'jogador' ? ' do atleta' : ' da equipe') : ''}${c.corte ? ', corte ' + dataBR(c.corte) : ''}`;
async function salvarFiltro() { const n = await pedirTexto('Salvar filtros', 'Nome da combinação', descFiltro(est.ctx).slice(0, 110)); if (n) { await salvarDoc('filtros', novoId(), { nome: n, ctx: { ...est.ctx } }); avisar('Combinação salva: ' + n); } }
async function abrirFiltros() {
  const l = await docs('filtros');
  const d = janela('Combinações salvas', l.length ? h('ul.lista', l.map(x => h('li', h('button.bt', { onclick: () => { est.ctx = { ...est.ctx, ...x.dados.ctx }; d.close(); contexto(); } }, x.dados.nome), h('span.fraco', descFiltro(x.dados.ctx)), h('button.bt.n.perigo.esp', { onclick: async e => { try { await apagarDoc('filtros', x.id); e.target.closest('li').remove(); } catch (z) { falhar(z); } } }, 'Apagar')))) : h('p.vazio', 'Nenhuma combinação salva. Ajuste temporada, fase e período e use Filtros, Salvar combinação atual.'));
}
/* A página pode limitar as temporadas selecionáveis (participação confirmada). */
export function limitarTemporadas(anos) { barra.so = anos; for (const o of barra.ano.options) o.disabled = !!anos && !anos.includes(+o.value); }
export async function contexto(x) { if (x) Object.assign(est.ctx, x); salvarPref('ctx', est.ctx); topo(); await render(true); }

const CEL = () => !!est.info?.sistema;
export function tema(t) { document.documentElement.dataset.tema = t; window.QuadraCelular?.tema(t === 'escuro'); salvarPref('tema', t); topo(); render(true); }
let telaCheia = false;
export function cheia() { telaCheia = !telaCheia; api('janela/' + (telaCheia ? 'cheia' : 'normal'), { metodo: 'POST' }).catch(() => {}); if (!window.chrome?.webview) (telaCheia ? document.documentElement.requestFullscreen?.() : document.exitFullscreen?.())?.catch?.(() => {}); }
export async function encerrar() { trocar(document.body, h('div.carga', { style: 'width:100%' }, h('p', 'Encerrando as rotinas. A janela fecha em seguida.'))); await api('janela/fechar', { metodo: 'POST' }).catch(() => {}); }
export function atalhos() { const l = [['Ctrl + K', 'Buscar atletas, equipes e jogos'], ['Alt + J', 'Abrir o boletim'], ['Alt + B', 'Recolher ou abrir o menu'], ['F11', 'Tela cheia'], ['Ctrl + Q', 'Encerrar o Quadra NBA e suas rotinas'], ['Shift + clique', 'Somar critério na ordenação da tabela'], ['Alt + ← ou →', 'Mover a coluna focada'], ['?', 'Mostrar esta lista'], ['Esc', 'Fechar janela, menu ou dica']]; janela('Atalhos do teclado', h('table', h('tbody', l.map(([a, b]) => h('tr', h('td', h('b', a)), h('td.q', b)))))); }

/* Navegação */
let pagina = 0, controle;
const rotaDe = () => { const [c, q] = (location.hash.slice(2) || 'inicio').split('?'); const [r, id, ...z] = c.split('/').map(decodeURIComponent); return { r, id, z, q: new URLSearchParams(q || '') }; };
export const novaQuery = o => { const { r, id, q } = rotaDe(); for (const [k, v] of Object.entries(o)) v === null || v === '' ? q.delete(k) : q.set(k, v); history.replaceState(null, '', '#/' + r + (id ? '/' + id : '') + (q.size ? '?' + q : '')); };
async function temporada() {
  if (est.temp?.ano === est.ctx.ano) return;
  const t = await api('temporada?' + qs()); est.temp = t; est.eq = t.equipes;
}
export async function render(manter) {
  const n = ++pagina, { r, id, q } = rotaDe(), c = $('#conteudo'); controle?.abort(); controle = new AbortController(); dicaEm({}, null);
  if (!manter) barra.so = null; if (r !== 'jogador') { barra.so = null; }
  document.querySelectorAll('#lateral a.it').forEach(a => { const k = a.dataset.r, s = k === (r === 'studio' && id ? 'studio/' + id : r) || (k === 'equipes' && r === 'equipe') || (k === 'calendario' && r === 'jogo') || (k === 'estatisticas' && r === 'jogador') || (k === 'studio' && r === 'studio' && !id); s ? a.setAttribute('aria-current', 'page') : a.removeAttribute('aria-current'); });
  const aberto = r === 'studio' || pref('studioAberto', false); $('#sub-studio').hidden = !aberto; $('#bt-studio').textContent = aberto ? '▾' : '▸'; $('#bt-studio').setAttribute('aria-expanded', String(aberto));
  document.querySelectorAll('#baixo a').forEach(a => { const k = a.dataset.r; k === r || (k === 'calendario' && r === 'jogo') || (k === 'estatisticas' && r === 'jogador') ? a.setAttribute('aria-current', 'page') : a.removeAttribute('aria-current'); });
  const lat = $('#lateral'), atual = lat.querySelector('a[aria-current]'); if (atual && (atual.offsetTop < lat.scrollTop + 50 || atual.offsetTop + atual.offsetHeight > lat.scrollTop + lat.clientHeight - 10)) lat.scrollTop = atual.offsetTop - lat.clientHeight / 2;
  const rolagem = manter ? c.scrollTop : 0;
  const t = setTimeout(() => n === pagina && trocar(c, carga()), manter ? 600 : 90);
  try {
    if (!est.info.temporadas.some(t => t.instalada) && !['tarefas', 'ajustes', 'sobre'].includes(r)) { clearTimeout(t); return trocar(c, faltaTemporada(est.info.temporadas.find(t => t.ano === est.ctx.ano) || est.info.temporadas[0], 'Nenhuma temporada instalada', h('p', est.info.sistema ? 'O aplicativo veio sem dados. Baixe a primeira temporada para começar.' : 'A pasta Dados não está ao lado do aplicativo. Coloque-a lá, ou baixe a primeira temporada.'))); }
    const sel = est.info.temporadas.find(t => t.ano === est.ctx.ano);
    if (sel && !sel.instalada && !['tarefas', 'ajustes', 'sobre'].includes(r)) { clearTimeout(t); document.title = sel.nome + ' | Quadra NBA'; return trocar(c, faltaTemporada(sel)); }
    if (est.info.temporadas.some(t => t.instalada) && sel?.instalada !== false) await temporada();
    limitarTemporadas(barra.so);
    const f = ROTAS[r]; if (!f) throw new ErroApi('Página não encontrada.');
    let tit = '';
    const e = await f({ id, q, sinal: controle.signal, titulo: x => { tit = x; } });
    if (n !== pagina) return;
    clearTimeout(t); trocar(c, e); c.scrollTop = rolagem;
    tit ||= e.querySelector?.('h1')?.textContent || r; document.title = tit + ' | Quadra NBA'; abas(r, id, tit);
    if (!manter && document.activeElement !== $('#busca-global')) c.focus({ preventScroll: true });
  } catch (e) {
    clearTimeout(t); if (n !== pagina || e.name === 'AbortError') return;
    if (!(e instanceof ErroApi)) { console.error(e); registrar(e.stack || e); }
    trocar(c, h('div.pag', h('h1', 'Não foi possível abrir esta página'), h('div.aviso.erro', h('p', e instanceof ErroApi ? e.message : 'Ocorreu uma falha ao montar a tela.')), h('div.linha', h('button.bt.p', { onclick: () => { est.temp = null; render(); } }, 'Tentar novamente'), h('a.bt', { href: '#/inicio' }, 'Ir para o início'))));
  }
}
function abas(r, id, t) {
  let l = pref('abas', []); const k = '#/' + r + (id ? '/' + id : '');
  if (t) { const i = l.findIndex(a => a.k === k); if (i < 0) l = [...l, { k, t }].slice(-9); else l = l.map((a, j) => j === i ? { k, t } : a); salvarPref('abas', l); }
  const cx = $('#abas'); trocar(cx, l.map(a => h('span', { 'data-at': a.k === k }, h('a', { href: a.k, title: a.t, 'aria-current': a.k === k ? 'page' : null }, a.t), h('button', { 'aria-label': 'Fechar aba ' + a.t, onclick: () => { const m = pref('abas', []), i = m.findIndex(b => b.k === a.k); salvarPref('abas', m.filter(b => b.k !== a.k)); if (a.k === k) location.hash = (m[i - 1] || m[i + 1])?.k || '#/inicio'; else abas(r, id); } }, '✕'))));
  const at = cx.querySelector('[data-at]'); if (at) cx.scrollLeft = Math.max(0, at.offsetLeft - cx.offsetLeft - (cx.clientWidth - at.offsetWidth) / 2);
}
async function acompanhar() { // avisa quando a coleta traz jogos novos
  try {
    const i = await api('estado'), a = est.info.temporadas.find(t => t.ano === i.atual), b = i.temporadas.find(t => t.ano === i.atual);
    if (b.geradoEm !== a?.geradoEm) { est.info = i; est.temp = null; esquecerAtletas(); avisar(`Dados de ${b.nome} atualizados até ${dataBR(b.dadosAte)}.`); if (rotaDe().r === 'inicio') render(true); }
  } catch { }
}
/* Falhas da interface entram no registro local, visível em Sobre. */
let falhas = 0;
const registrar = m => { if (falhas++ < 20) fetch('api/registro', { method: 'POST', headers: { 'X-Quadra': '1' }, body: JSON.stringify({ texto: String(m).slice(0, 600), rota: rotaDe().r }) }).catch(() => {}); };
addEventListener('error', e => { if (e.message && !e.message.startsWith('ResizeObserver')) registrar(`${e.message} (${(e.filename || '').split('/').at(-1)}:${e.lineno})`); });
addEventListener('unhandledrejection', e => { if (e.reason?.name !== 'AbortError' && !(e.reason instanceof ErroApi)) registrar(e.reason?.stack || e.reason); });
async function iniciar() {
  try {
    est.info = await api('estado'); est.prefs = est.info.prefs;
  } catch (e) { return trocar($('#conteudo'), h('div.aviso.erro', e.message)); }
  document.documentElement.dataset.tema = pref('tema', matchMedia('(prefers-color-scheme:dark)').matches ? 'escuro' : 'claro');
  window.QuadraCelular?.tema(document.documentElement.dataset.tema === 'escuro');
  document.documentElement.style.fontSize = pref('letra', 15) + 'px';
  document.body.classList.toggle('recolhido', pref('recolhido', false));
  Object.assign(est.ctx, pref('ctx', {}));
  const inst = est.info.temporadas.filter(t => t.instalada); if (inst.length && !inst.some(t => t.ano === est.ctx.ano)) est.ctx.ano = inst[0].ano;
  iniciarDicas(); menuLateral(); topo(); menuBaixo();
  addEventListener('hashchange', () => { if (document.body.dataset.gaveta) gaveta(); render(); });
  addEventListener('keydown', e => {
    const k = e.key.toLowerCase(), campo = /input|textarea|select/i.test(e.target.tagName);
    if (e.ctrlKey && k === 'k') { e.preventDefault(); $('#busca-global')?.focus(); }
    else if (e.altKey && k === 'j') { e.preventDefault(); location.hash = '#/studio/boletim'; }
    else if (e.altKey && k === 'b') { e.preventDefault(); recolher(); }
    else if (e.ctrlKey && k === 'q') { e.preventDefault(); encerrar(); }
    else if (e.key === 'F11') { e.preventDefault(); cheia(); }
    else if (e.key === 'Escape' && document.body.dataset.gaveta && !document.querySelector('dialog[open]')) gaveta();
    else if (e.key === '?' && !campo) atalhos();
  });
  await render(); setInterval(acompanhar, 60000);
  const v = pref('versaoVista', ''); if (v !== est.info.versao) { salvarPref('versaoVista', est.info.versao); if (v || pref('ctx')) avisar(h('span', `Quadra NBA ${est.info.versao} em uso. `, h('a', { href: '#/sobre', style: 'color:inherit' }, 'Ver novidades')), false, 12000); }
}
iniciar();
