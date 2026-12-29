// Peças comuns: DOM, API, contexto, formatação, tabelas, menus e janelas.
export const $ = (s, r = document) => r.querySelector(s);
const NS = 'http://www.w3.org/2000/svg';
const SVG = new Set('svg g path rect circle line text tspan title polyline polygon defs linearGradient stop clipPath image'.split(' '));

export function h(t, a, ...f) {
  const [tag, ...cs] = t.split('.');
  const e = SVG.has(tag) ? document.createElementNS(NS, tag) : document.createElement(tag || 'div');
  if (cs.length) e.setAttribute('class', cs.join(' '));
  if (a !== null && a !== undefined && (typeof a !== 'object' || a instanceof Node || Array.isArray(a))) { f.unshift(a); a = null; }
  for (const [k, v] of Object.entries(a || {})) {
    if (v === null || v === undefined || v === false) continue;
    if (k.startsWith('on')) e.addEventListener(k.slice(2), v);
    else if (k === 'value' || k === 'checked' || k === 'disabled' || k === 'selected' || k === 'indeterminate') e[k] = v;
    else if (k === 'class') e.setAttribute('class', [...cs, v].join(' '));
    else e.setAttribute(k, v === true ? '' : v);
  }
  por(e, f);
  return e;
}
export function por(e, f) {
  for (const x of [f].flat(9)) if (x !== null && x !== undefined && x !== false) e.append(x instanceof Node ? x : String(x));
  return e;
}
export function trocar(e, ...f) { e.replaceChildren(); return por(e, f); }

/* API */
export class ErroApi extends Error {}
export async function api(cam, op = {}) {
  const o = { signal: op.sinal, method: op.metodo || (op.corpo !== undefined ? 'POST' : 'GET'), headers: {} };
  if (o.method !== 'GET') o.headers['X-Quadra'] = '1';
  if (op.corpo !== undefined) o.body = op.corpo instanceof Blob ? op.corpo : JSON.stringify(op.corpo);
  let r;
  try { r = await fetch('api/' + cam, o); } catch (e) {
    if (e.name === 'AbortError') throw e;
    throw new ErroApi('O Quadra NBA não respondeu. Feche e abra o aplicativo.');
  }
  if (op.arquivo && r.ok) {
    const n = /filename="([^"]+)"/.exec(r.headers.get('Content-Disposition') || '');
    return { blob: await r.blob(), nome: n ? n[1] : 'arquivo' };
  }
  const j = await r.json().catch(() => ({ erro: 'Resposta inválida.' }));
  if (!r.ok) throw new ErroApi(j.erro || 'Falha ao carregar.');
  return j;
}
export const salvarPref = (k, v) => { est.prefs[k] = v; return api('pref/' + k, { metodo: 'PUT', corpo: v }).catch(falhar); };
export const pref = (k, p) => est.prefs[k] ?? p;
export const docs = c => api('doc/' + c);
export const salvarDoc = (c, id, d) => api(`doc/${c}/${encodeURIComponent(id)}`, { metodo: 'PUT', corpo: d });
export const apagarDoc = (c, id) => api(`doc/${c}/${encodeURIComponent(id)}`, { metodo: 'DELETE' });
export const novoId = () => Date.now().toString(36) + Math.random().toString(36).slice(2, 6);

/* Contexto sincronizado na barra superior */
export const est = { ctx: { ano: 2026, fase: 'RS', periodo: 'tudo', base: 'time', de: '', ate: '', corte: '' }, prefs: {}, info: null, eq: {}, temp: null };
export const qs = (x = {}) => {
  const p = new URLSearchParams();
  for (const [k, v] of Object.entries({ ...est.ctx, ...x })) if (v !== '' && v !== null && v !== undefined) p.set(k, v);
  return p.toString();
};
export const pedir = (cam, x, sinal) => api(cam + '?' + qs(x), { sinal });
export const nomeTemp = a => a + '–' + String((a + 1) % 100).padStart(2, '0');
export const FASES = { RS: 'Temporada regular', PO: 'Playoffs', PI: 'Play-in', CUP: 'Final da Copa', TODAS: 'Todas as fases' };
export const PERIODOS = { tudo: 'Temporada inteira', u5: 'Últimos 5 jogos', u10: 'Últimos 10 jogos', u15: 'Últimos 15 jogos', u20: 'Últimos 20 jogos', pre: 'Antes do All-Star', pos: 'Depois do All-Star', casa: 'Em casa', fora: 'Fora de casa', datas: 'Período personalizado' };

/* Formatação */
const nf = {};
export const fmt = (v, d = 1) => v === null || v === undefined || v === '' || Number.isNaN(v) ? '–' : typeof v !== 'number' ? String(v) : (nf[d] ||= new Intl.NumberFormat('pt-BR', { minimumFractionDigits: d, maximumFractionDigits: d })).format(Object.is(v, -0) || Math.abs(v) < .5 * 10 ** -d ? 0 : v).replace('-', '−');
export const sinal = (v, d = 1) => typeof v !== 'number' ? '–' : (v > 0 && fmt(v, d) !== fmt(0, d) ? '+' : '') + fmt(v, d);
export const dataBR = d => d && d.length >= 10 ? d.slice(8, 10) + '/' + d.slice(5, 7) + '/' + d.slice(0, 4) : '–';
export const diaMes = d => d ? d.slice(8, 10) + '/' + d.slice(5, 7) : '–';
const hz = o => new Intl.DateTimeFormat('pt-BR', { timeZone: 'America/Sao_Paulo', ...o });
export const hora = s => { const d = new Date(s); return s && !isNaN(d) ? hz({ hour: '2-digit', minute: '2-digit' }).format(d) : ''; };
export const diaHora = s => { const d = new Date(s); return s && !isNaN(d) ? hz({ day: '2-digit', month: '2-digit', hour: '2-digit', minute: '2-digit' }).format(d) : ''; };
export const pc = (v, d = 1) => typeof v === 'number' ? fmt(v, typeof d === 'number' ? d : 1) + '%' : '–';
export const quando = s => { const d = new Date(s); return s && !isNaN(d) ? hz({ day: '2-digit', month: '2-digit', year: 'numeric', hour: '2-digit', minute: '2-digit' }).format(d).replace(',', '') : '–'; };
export const relogio = s => Math.floor(s / 60) + ':' + String(Math.floor(s % 60)).padStart(2, '0');
export const norm = s => String(s ?? '').normalize('NFD').replace(/[\u0300-\u036f]/g, '').toLowerCase();
export const esc = s => String(s ?? '').replace(/[&<>"']/g, c => '&#' + c.charCodeAt(0) + ';');

/* Indicadores: rótulo, explicação, casas, tipo */
const M = (r, d, c = 1, x = {}) => ({ r, d, c, ...x });
export const METS = {
  j: M('J', 'Jogos em que o atleta entrou em quadra.', 0, { cont: 1 }), tit: M('Tit.', 'Jogos como titular.', 0, { cont: 1 }), v: M('V', 'Vitórias nos jogos em que atuou.', 0, { cont: 1 }), vit: M('V%', 'Percentual de vitórias nos jogos em que atuou.'),
  mint: M('Min. totais', 'Minutos somados no recorte.', 0, { cont: 1 }), min: M('Min.', 'Minutos.'), posses: M('Posses', 'Posses de ataque com o atleta em quadra.', 0, { cont: 1 }),
  pts: M('PTS', 'Pontos.'), reb: M('REB', 'Rebotes totais.'), orb: M('RO', 'Rebotes ofensivos.'), drb: M('RD', 'Rebotes defensivos.'), ast: M('AST', 'Assistências.'), stl: M('ROU', 'Roubos de bola.'), blk: M('TOC', 'Tocos.'), tov: M('ERR', 'Erros (turnovers).', 1, { inv: 1 }), pf: M('FAL', 'Faltas cometidas.', 1, { inv: 1 }), pra: M('P+R+A', 'Pontos, rebotes e assistências somados.'),
  fgm: M('FGC', 'Arremessos de quadra convertidos.'), fga: M('FGT', 'Arremessos de quadra tentados.'), fg: M('FG%', 'Aproveitamento de quadra: convertidos ÷ tentados.'), fg3m: M('3PC', 'Cestas de três.'), fg3a: M('3PT', 'Tentativas de três.'), fg3: M('3P%', 'Aproveitamento de três pontos.'), ftm: M('LLC', 'Lances livres convertidos.'), fta: M('LLT', 'Lances livres tentados.'), ft: M('LL%', 'Aproveitamento de lances livres.'),
  efg: M('eFG%', 'Aproveitamento efetivo: (FGC + 0,5 × 3PC) ÷ FGT. Dá à bola de três o peso extra que ela vale.'), ts: M('TS%', 'True Shooting: pontos ÷ (2 × (FGT + 0,44 × LLT)). Junta dois, três e lances livres.'), tsrel: M('TS% rel.', 'TS% do atleta menos o TS% da liga no mesmo recorte, em pontos percentuais.', 1, { sin: 1 }),
  tpar: M('3PT/FGT', 'Percentual dos arremessos tentados de três.'), ftr: M('LLT/FGT', 'Lances livres tentados por arremesso de quadra.', 2),
  usg: M('Uso%', 'Percentual das posses da equipe encerradas pelo atleta (arremesso, lance livre ou erro) enquanto estava em quadra.'), astp: M('AST%', 'Percentual das cestas dos companheiros assistidas pelo atleta.'), asttov: M('AST/ERR', 'Assistências por erro.', 2), tovp: M('ERR%', 'Erros a cada 100 posses usadas.', 1, { inv: 1 }),
  orbp: M('RO%', 'Percentual dos rebotes ofensivos disponíveis que o atleta pegou.'), drbp: M('RD%', 'Percentual dos rebotes defensivos disponíveis que o atleta pegou.'), rebp: M('REB%', 'Percentual de todos os rebotes disponíveis.'), stlp: M('ROU%', 'Roubos a cada 100 posses adversárias.'), blkp: M('TOC%', 'Percentual dos arremessos de dois adversários bloqueados.'),
  pace: M('Ritmo', 'Posses por 48 minutos.'), ortg: M('ORtg', 'Pontos da equipe a cada 100 posses com o atleta em quadra.'), drtg: M('DRtg', 'Pontos sofridos pela equipe a cada 100 posses com o atleta em quadra. Menor é melhor.', 1, { inv: 1 }), net: M('Net', 'Saldo por 100 posses com o atleta em quadra (ORtg − DRtg).', 1, { sin: 1 }), offnet: M('Net fora', 'Saldo da equipe por 100 posses com o atleta fora de quadra.', 1, { sin: 1 }), onoff: M('Dentro/fora', 'Saldo por 100 posses com o atleta em quadra menos o saldo sem ele. Mede o conjunto, não só o atleta.', 1, { sin: 1 }),
  pm: M('+/−', 'Saldo do placar com o atleta em quadra.', 1, { sin: 1 }), gs: M('Game Score', 'Fórmula de John Hollinger que resume o box score em uma nota. 10 é uma partida média.'),
  rapm: M('RAPM', 'Impacto por 100 posses ajustado pelos companheiros e adversários. Calculado e publicado pela fonte dos dados; vale para a temporada inteira.', 1, { sin: 1 }), orapm: M('RAPM of.', 'Parte ofensiva do RAPM.', 1, { sin: 1 }), drapm: M('RAPM def.', 'Parte defensiva do RAPM. Positivo é melhor.', 1, { sin: 1 }),
  bpm: M('BPM (fonte)', 'Estimativa de impacto pelo box score publicada pela fonte dos dados. Pode diferir do BPM do Basketball Reference.', 1, { sin: 1 }), obpm: M('OBPM (fonte)', 'Parte ofensiva do BPM da fonte.', 1, { sin: 1 }), dbpm: M('DBPM (fonte)', 'Parte defensiva do BPM da fonte.', 1, { sin: 1 }), war: M('WAR (fonte)', 'Vitórias acima de um substituto estimadas pela fonte. Não é VORP nem Win Shares.', 1, { sin: 1 }),
  dd: M('DD', 'Duplos-duplos.', 0, { cont: 1 }), td: M('TD', 'Triplos-duplos.', 0, { cont: 1 }),
  faro: M('% no aro', 'Percentual dos arremessos tentados na área restrita.'), paro: M('FG% aro', 'Aproveitamento na área restrita.'), fmedia: M('% média', 'Percentual dos arremessos de média distância.'), pmedia: M('FG% média', 'Aproveitamento de média distância.'), fcanto: M('% cantos', 'Percentual dos arremessos nos cantos de três.'), pcanto: M('3P% cantos', 'Aproveitamento nos cantos de três.'), fpull3: M('% 3 no drible', 'Percentual das bolas de três em pull-up ou step back.'), ppull3: M('3P% no drible', 'Aproveitamento de três em pull-up ou step back.'), fmov3: M('% 3 em mov.', 'Percentual das bolas de três em movimento (running).'), pmov3: M('3P% em mov.', 'Aproveitamento de três em movimento.'),
  idade: M('Idade', 'Idade em anos completos na data de corte.', 0, { cont: 1 }), alt: M('Altura', 'Altura em centímetros.', 0, { cont: 1 }),
  saldo: M('Saldo', 'Saldo médio de pontos por jogo.', 1, { sin: 1 }), ptsc: M('PTS sofr.', 'Pontos sofridos por jogo.', 1, { inv: 1 }), oefg: M('eFG% sofr.', 'eFG% permitido aos adversários.', 1, { inv: 1 }), otovp: M('ERR% forç.', 'Erros forçados a cada 100 posses adversárias.'), oftr: M('LLT/FGT sofr.', 'Lances livres cedidos por arremesso adversário.', 2, { inv: 1 }), d: M('D', 'Derrotas.', 0, { cont: 1, inv: 1 }),
};
export const rot = k => METS[k]?.r || k;
export const valor = (k, v) => typeof v !== 'number' ? '–' : METS[k]?.sin ? sinal(v, METS[k].c) : fmt(v, METS[k]?.c ?? 1);
export const dica = k => METS[k] ? { 'data-dica': METS[k].r + ': ' + METS[k].d, tabindex: 0 } : {};
export const INDISP = 'PER, VORP, Win Shares e WS/48 não são exibidos: a fonte não os publica e reproduzi-los exige tabelas de ajuste que este pacote não traz. Tipos de jogada, rastreamento e indicadores de esforço ficam em Jogadas e rastreamento.';

/* Imagens com alternativa local */
const CORES = { ATL: '#c8102e', BOS: '#007a33', BKN: '#111', CHA: '#1d1160', CHI: '#ce1141', CLE: '#6f263d', DAL: '#00538c', DEN: '#0e2240', DET: '#1d42ba', GSW: '#1d428a', HOU: '#ce1141', IND: '#002d62', LAC: '#0c2340', LAL: '#552583', MEM: '#12173f', MIA: '#98002e', MIL: '#00471b', MIN: '#0c2340', NOP: '#0c2340', NYK: '#006bb6', OKC: '#007ac1', ORL: '#0077c0', PHI: '#006bb6', PHX: '#1d1160', POR: '#b8152a', SAC: '#5a2d81', SAS: '#333', TOR: '#a00d2d', UTA: '#002b5c', WAS: '#002b5c' };
const semImg = new Set();
export const eq = id => est.eq[id] || {};
export function logo(id, c = '', alt) {
  const s = eq(id).sigla || '–';
  const local = () => h('span.logo', { class: c, style: `background:${CORES[s] || '#345'};color:#fff`, 'aria-hidden': 'true' }, s);
  if (!id || pref('semImagens', false) || semImg.has(id)) return local();
  const i = h('img.logo', { class: c, src: `https://cdn.nba.com/logos/nba/${id}/global/L/logo.svg`, alt: alt ?? '', loading: 'lazy' });
  i.addEventListener('error', () => { semImg.add(id); i.replaceWith(local()); });
  return i;
}
export const clique = () => (est.info?.sistema ? 'Toque' : 'Clique');
export const maq = () => (est.info?.sistema ? 'aparelho' : 'computador');
// No celular, a área .flt fica recolhida atrás deste botão; em telas largas ele não aparece.
export const btFiltros = (n = 0, area, nome = 'Filtros') => h('button.bt.bt-flt', { 'aria-expanded': String(!!area?.classList.contains('aberto')), onclick: e => { const b = e.currentTarget; b.setAttribute('aria-expanded', String(b.parentNode.classList.toggle('aberto'))); } }, n ? `${nome} (${n})` : nome);
export function foto(pid, nome = '', c = '') {
  const ini = nome.split(' ').filter(Boolean).map(x => x[0]); const t = (ini[0] || '') + (ini.length > 1 ? ini.at(-1) : '');
  const local = () => h('span.foto', { class: c, 'aria-hidden': 'true' }, t);
  if (!pid || pid < 0 || pref('semImagens', false) || semImg.has(pid)) return local();
  const i = h('img.foto', { class: c, src: `https://cdn.nba.com/headshots/nba/latest/260x190/${pid}.png`, alt: c === 'g' ? 'Foto de ' + nome : '', loading: 'lazy' });
  i.addEventListener('error', () => { semImg.add(pid); i.replaceWith(local()); });
  return i;
}
export const linkJ = (pid, nome, x = '') => h('a', { href: `#/jogador/${pid}${x}` }, nome);
export const linkT = (id, longo) => h('span.nome', logo(id), h('a', { href: '#/equipe/' + id }, longo ? eq(id).nome || '–' : eq(id).sigla || '–'));

/* Avisos, janelas, menus */
export function avisar(t, falha, ms) {
  const d = h('div', { class: falha ? 'falha' : '' }, t);
  $('#avisos').append(d); setTimeout(() => d.remove(), ms || (falha ? 9000 : 4500));
}
export const falhar = e => { if (e?.name !== 'AbortError') { avisar(e.message || String(e), true); if (!(e instanceof ErroApi)) console.error(e); } };
export function janela(titulo, miolo, acoes = [], larg) {
  const d = h('dialog.jan', { 'aria-label': titulo, style: larg ? `--larg:${larg}px` : '' });
  const f = () => { d.close(); };
  por(d, [h('header', h('h2', titulo), h('button.bt.n', { onclick: f, 'aria-label': 'Fechar janela' }, '✕')), h('div.miolo', miolo),
    acoes.length && h('footer', acoes.map(a => h('button.bt', { class: a.p ? 'p' : a.perigo ? 'perigo' : '', onclick: async ev => { ev.target.disabled = true; try { if (await a.f() !== false) f(); } catch (e) { falhar(e); } ev.target.disabled = false; } }, a.r)))]);
  d.addEventListener('close', () => d.remove());
  document.body.append(d); d.showModal();
  return d;
}
export const confirmar = (t, texto, r = 'Confirmar') => new Promise(ok => {
  const d = janela(t, h('p', texto), [{ r: 'Cancelar', f: () => ok(false) }, { r, p: 1, f: () => ok(true) }]);
  d.addEventListener('close', () => ok(false));
});
export const pedirTexto = (t, rotulo, v = '', r = 'Salvar') => new Promise(ok => {
  const i = h('input', { value: v, maxlength: 120 });
  const go = () => { const x = i.value.trim(); if (!x) { avisar('Preencha: ' + rotulo.toLowerCase() + '.', true); return false; } ok(x); };
  const d = janela(t, h('label.campo', rotulo, i), [{ r: 'Cancelar', f: () => ok(null) }, { r, p: 1, f: go }]);
  i.addEventListener('keydown', e => { if (e.key === 'Enter') { e.preventDefault(); if (go() !== false) d.close(); } });
  d.addEventListener('close', () => ok(null)); i.focus(); i.select();
});
export function menu(rotulo, itens, op = {}) {
  const b = h('button.bt', { class: op.c || '', 'aria-haspopup': 'menu', 'aria-expanded': 'false', 'aria-label': op.aria, onclick: abrir }, rotulo, op.sem ? null : ' ▾');
  function abrir() {
    if (b.getAttribute('aria-expanded') === 'true') return;
    const its = (typeof itens === 'function' ? itens() : itens).filter(Boolean);
    const m = h('div.menu', { role: 'menu' }, its.map(i => h('button', { role: 'menuitem', onclick: () => { fechar(); Promise.resolve(i.f()).catch(falhar); } }, i.r)));
    const pai = b.closest('dialog') || document.body; pai.append(m); b.setAttribute('aria-expanded', 'true');
    const r = b.getBoundingClientRect();
    m.style.left = Math.max(6, Math.min(r.left, innerWidth - m.offsetWidth - 6)) + 'px';
    m.style.top = (r.bottom + 4 + m.offsetHeight > innerHeight ? Math.max(6, r.top - m.offsetHeight - 4) : r.bottom + 4) + 'px';
    const fora = e => { if (!m.contains(e.target)) fechar(); };
    const tec = e => {
      const v = [...m.children], k = v.indexOf(document.activeElement);
      if (e.key === 'Escape') { e.preventDefault(); e.stopPropagation(); fechar(); b.focus(); }
      if (e.key === 'ArrowDown') { e.preventDefault(); v[(k + 1) % v.length]?.focus(); }
      if (e.key === 'ArrowUp') { e.preventDefault(); v[(k - 1 + v.length) % v.length]?.focus(); }
      if (e.key === 'Tab') fechar();
    };
    function fechar() { m.remove(); b.setAttribute('aria-expanded', 'false'); document.removeEventListener('pointerdown', fora, true); document.removeEventListener('keydown', tec, true); }
    setTimeout(() => document.addEventListener('pointerdown', fora, true)); document.addEventListener('keydown', tec, true);
    m.firstChild?.focus();
  }
  return b;
}

/* Campos */
export const campo = (r, el) => h('label.campo', r, el);
export const opcoes = (o, v, f, x = {}) => h('select', { ...x, onchange: e => f?.(e.target.value) }, (Array.isArray(o) ? o.map(i => Array.isArray(i) ? i : [i, i]) : Object.entries(o)).map(([k, r]) => h('option', { value: k, selected: String(k) === String(v) }, r)));
export function segs(o, v, f, rotulo) {
  const e = h('div.seg', { role: 'group', 'aria-label': rotulo });
  for (const [k, r] of Array.isArray(o) ? o : Object.entries(o)) e.append(h('button', { type: 'button', 'aria-pressed': String(String(k) === String(v)), onclick: ev => { for (const b of e.children) b.setAttribute('aria-pressed', 'false'); ev.currentTarget.setAttribute('aria-pressed', 'true'); f(k); } }, r));
  return e;
}
export const marcar = (r, v, f) => h('label.marcar', h('input', { type: 'checkbox', checked: !!v, onchange: e => f(e.target.checked) }), r);
export const numero = (v, f, x = {}) => h('input', { type: 'number', value: v ?? '', style: 'width:92px', ...x, onchange: e => f(e.target.value === '' ? null : +e.target.value) });
export const times = () => Object.values(est.eq).sort((a, b) => a.nome.localeCompare(b.nome));
export const selTime = (v, f, vazio) => opcoes([...(vazio ? [['', vazio]] : []), ...times().map(t => [t.id, t.nome])], v, x => f(x ? +x : 0));
export const adiar = (f, ms = 220) => { let t; return (...a) => { clearTimeout(t); t = setTimeout(() => f(...a), ms); }; };

let elenco = {};
export async function atletas(ano = est.ctx.ano) { // atletas com participação na temporada, em qualquer fase
  if (elenco.ano !== ano) elenco = { ano, p: api(`tabela?ano=${ano}&fase=TODAS`).then(d => d.linhas.map(l => ({ id: l.pid, nome: l.nome, time: l.time, pos: l.pos, idade: l.idade, min: l.v.mint }))) };
  return elenco.p.catch(e => { elenco = {}; throw e; });
}
export const esquecerAtletas = () => { elenco = {}; };
/* Busca com sugestões; fonte devolve [{id,nome,det,tipo}] */
export function buscador(fonte, escolher, op = {}) {
  let ls = [], k = -1, n = 0;
  const i = h('input', { type: 'search', placeholder: op.ph || 'Nome do atleta', role: 'combobox', 'aria-expanded': 'false', 'aria-autocomplete': 'list', 'aria-label': op.aria || op.ph || 'Buscar atleta', value: op.v || '', autocomplete: 'off', ...(op.at || {}) });
  const c = h('div.sug', { role: 'listbox', hidden: true });
  const fechar = () => { c.hidden = true; k = -1; i.setAttribute('aria-expanded', 'false'); };
  const pegar = x => { fechar(); i.value = op.limpar ? '' : x.nome; escolher(x); };
  const marca = () => [...c.children].forEach((b, j) => { b.setAttribute('aria-selected', j === k); if (j === k) b.scrollIntoView({ block: 'nearest' }); });
  const ver = adiar(async () => {
    const q = i.value.trim(), m = ++n;
    if (q.length < 2) return fechar();
    try { ls = await fonte(q); } catch (e) { return falhar(e); }
    if (m !== n) return;
    trocar(c, ls.length ? ls.map(x => h('button', { type: 'button', role: 'option', tabindex: -1, onmousedown: e => e.preventDefault(), onclick: () => pegar(x) }, x.tipo === 'equipe' ? logo(x.id) : x.tipo === 'jogo' ? h('span.tag', 'Jogo') : foto(x.id, x.nome), h('span', x.nome), h('small', x.det || ''))) : h('p.vazio', 'Nada encontrado para “' + q + '”.'));
    c.hidden = false; i.setAttribute('aria-expanded', 'true'); k = ls.length ? 0 : -1; marca();
  }, 130);
  i.addEventListener('input', ver);
  i.addEventListener('focus', () => i.select());
  i.addEventListener('blur', () => setTimeout(fechar, 120));
  i.addEventListener('keydown', e => {
    if (c.hidden) return;
    if (e.key === 'ArrowDown') { e.preventDefault(); k = Math.min(k + 1, ls.length - 1); marca(); }
    if (e.key === 'ArrowUp') { e.preventDefault(); k = Math.max(k - 1, 0); marca(); }
    if (e.key === 'Enter' && ls[k]) { e.preventDefault(); pegar(ls[k]); }
    if (e.key === 'Escape') { e.stopPropagation(); fechar(); }
  });
  const e = h('div.esc', i, c); e.campo = i; return e;
}
export const selAtleta = (escolher, op = {}) => buscador(async q => {
  const v = await atletas(op.ano), n = norm(q);
  return v.filter(a => norm(a.nome).includes(n) && (!op.time || a.time === op.time())).sort((a, b) => b.min - a.min).slice(0, 14).map(a => ({ ...a, tipo: 'jogador', det: (eq(a.time).sigla || '') + ' ' + a.pos }));
}, escolher, op);

/* Arquivos */
export async function baixar(b, nome) {
  if (est.info?.salva && b.size < 6e7) try { // na janela do aplicativo, quem grava é o programa, e o aviso só vem depois
    const r = await api('arquivos?nome=' + encodeURIComponent(nome), { corpo: b }), an = window.QuadraCelular;
    if (an) { const f = an.guardar(r.nome); if (f) throw new ErroApi(f); if (est.info.sistema === 'ios') return; // no iPhone, a própria folha de compartilhamento pergunta onde guardar
      return avisar(h('span.salvo', h('span', 'Arquivo salvo em Downloads: ', h('b', r.nome)), h('button.bt', { onclick: () => an.compartilhar(r.nome) }, 'Compartilhar')), false, 12000); }
    const m = h('button.bt', { onclick: async () => { m.disabled = true; try { await api('arquivos/mostrar', { corpo: { caminho: r.caminho } }); } catch (e) { falhar(e); } m.disabled = false; } }, 'Mostrar na pasta');
    return avisar(h('span.salvo', h('span', 'Arquivo salvo em Downloads: ', h('b', r.nome)), m), false, 12000);
  } catch (e) { return falhar(e); }
  const a = h('a', { href: URL.createObjectURL(b), download: nome }); document.body.append(a); a.click(); a.remove(); setTimeout(() => URL.revokeObjectURL(a.href), 60000);
  avisar(h('span', 'Download iniciado: ', h('b', nome), '. Acompanhe na lista de downloads.'), false, 9000);
}
export const baixarTexto = (t, nome, tipo = 'text/plain') => baixar(new Blob([t], { type: tipo + ';charset=utf-8' }), nome);
export const escolherArquivo = aceita => new Promise(ok => { const i = h('input', { type: 'file', accept: aceita, onchange: () => ok(i.files[0]) }); i.click(); });
export const csv = (c, l) => '\ufeff' + [c, ...l].map(x => x.map(v => { v = v ?? ''; const s = typeof v === 'number' ? String(v).replace('.', ',') : String(v); return /[;"\n]/.test(s) ? '"' + s.replace(/"/g, '""') + '"' : s; }).join(';')).join('\r\n');
export function lerCSV(t) {
  t = t.replace(/^\ufeff/, ''); const p = t.split('\n', 1)[0], sep = [';', '\t', ','].sort((a, b) => p.split(b).length - p.split(a).length)[0];
  const ls = []; let l = [], c = '', a = false;
  for (let i = 0; i < t.length; i++) {
    const x = t[i];
    if (a) { if (x === '"') { if (t[i + 1] === '"') { c += '"'; i++; } else a = false; } else c += x; } else if (x === '"') a = true; else if (x === sep) { l.push(c); c = ''; } else if (x === '\n') { l.push(c.replace(/\r$/, '')); ls.push(l); l = []; c = ''; } else c += x;
  }
  if (c || l.length) { l.push(c); ls.push(l); }
  const col = (ls.shift() || []).map(x => x.trim()); const dec = sep !== ',';
  const num = s => { const x = s.trim(); const y = dec ? x.replace(/\.(?=\d{3}\b)/g, '').replace(',', '.') : x; return x !== '' && /^-?\d*\.?\d+(e-?\d+)?$/i.test(y) ? +y : x; };
  return { colunas: col, linhas: ls.filter(x => x.some(y => y !== '')).map(x => col.map((_, i) => num(x[i] ?? ''))) };
}

/* Tabela: cabeçalho fixo, ordenação múltipla, filtros, colunas móveis, cópia e comparação.
   colunas: {k, r, v(l), f(v,l), n:numérica, d:dica, inv, larg:quebra} */
export function tabela(op) {
  const id = op.id, bruto = op.linhas || [];
  const so = {}, inteira = c => so[c.k] ??= bruto.every(l => { const v = c.v ? c.v(l) : l[c.k]; return typeof v !== 'number' || Number.isInteger(v); }); // casas decimais iguais na coluna inteira
  let cols = op.colunas.map((c, i) => ({ ...(METS[c.k] ? { r: METS[c.k].r, d: METS[c.k].d, n: true, f: (v, l) => typeof v === 'string' ? v : l && (!l.v || typeof l.v !== 'object') && Number.isInteger(v) && !METS[c.k].sin && inteira(c) ? fmt(v, 0) : valor(c.k, v), v: l => l.v && typeof l.v === 'object' ? l.v[c.k] ?? l[c.k] : l[c.k], inv: METS[c.k].inv } : {}), ...c, i }));
  const ordem = pref('col.' + id, null);
  if (ordem) cols.sort((a, b) => { const x = ordem.indexOf(a.k), y = ordem.indexOf(b.k); return (x < 0 ? 99 + a.i : x) - (y < 0 ? 99 + b.i : y); });
  let ord = op.ordem ? [op.ordem] : [], fil = {}, comF = false, lim = op.lim || 150;
  const sel = new Set();
  const get = (c, l) => c.v ? c.v(l) : l[c.k];
  const txt = (c, l) => { const v = get(c, l); return c.t ? c.t(v, l) : c.f ? c.f(v, l) : v ?? '–'; };
  const plano = x => { if (!(x instanceof Node)) return String(x ?? ''); const c = x.cloneNode(true); c.querySelectorAll?.('[aria-hidden=true]').forEach(e => e.remove()); return c.textContent; }; // sem a sigla que substitui o logo
  const passa = l => Object.entries(fil).every(([k, s]) => {
    if (!s) return true;
    const c = cols.find(y => y.k === k); const v = get(c, l);
    const m = /^\s*(>=|<=|>|<|=)?\s*(-?[\d.,]+)\s*$/.exec(s);
    if (c.n && m) { const n = +m[2].replace(',', '.'); if (typeof v !== 'number') return false; return m[1] === '<' ? v < n : m[1] === '<=' ? v <= n : m[1] === '=' ? Math.abs(v - n) < .05 : m[1] === '>' ? v > n : v >= n; }
    return norm(plano(txt(c, l))).includes(norm(s));
  });
  const visiveis = () => {
    const v = bruto.filter(passa);
    if (ord.length) v.sort((a, b) => {
      for (const [k, d] of ord) {
        const c = cols.find(y => y.k === k); if (!c) continue;
        let x = get(c, a), y = get(c, b); if (!c.n && x instanceof Node) { x = x.textContent; y = y.textContent; }
        const nx = x === null || x === undefined || x === '', ny = y === null || y === undefined || y === '';
        if (nx || ny) { if (nx && ny) continue; return nx ? 1 : -1; }
        const r = typeof x === 'number' && typeof y === 'number' ? x - y : String(x).localeCompare(String(y), 'pt-BR', { numeric: true });
        if (r) return d === 'd' ? -r : r;
      }
      return 0;
    });
    return v;
  };
  const caixa = h('div.rol', { style: op.alto ? `--alto:${op.alto}` : '', tabindex: 0, role: 'region', 'aria-label': op.titulo || 'Tabela' });
  const cont = h('span.fraco');
  const ordenar = (c, multi) => {
    const a = ord.find(o => o[0] === c.k), ini = c.n && !c.inv ? 'd' : 'a';
    if (multi) { if (!a) ord.push([c.k, ini]); else if (a[1] === ini) a[1] = ini === 'd' ? 'a' : 'd'; else ord = ord.filter(o => o !== a); } else ord = [[c.k, a && ord.length === 1 && a[1] === ini ? (ini === 'd' ? 'a' : 'd') : ini]];
    desenhar();
  };
  const mover = (k, alvo) => { const x = cols.findIndex(c => c.k === k), y = cols.findIndex(c => c.k === alvo); if (x < 0 || y < 0 || x === y) return; const [c] = cols.splice(x, 1); cols.splice(y, 0, c); salvarPref('col.' + id, cols.map(c => c.k)); desenhar(); };
  const corpo = h('tbody');
  let arr = null;
  const fixa = c => !c.n && c === cols.find(x => !x.n); // no celular, a primeira coluna de texto fica presa
  function linhas() {
    const v = visiveis();
    trocar(corpo, v.slice(0, lim).map((l, i) => {
      const ir = op.ir?.(l);
      const tr = h('tr', { class: [sel.has(l) && 'sel', op.classe?.(l, i)].filter(Boolean).join(' '), 'data-ir': ir, onclick: ir || op.clique ? e => { if (e.target.closest('a,button,input,label')) return; op.clique ? op.clique(l) : location.hash = ir; } : null });
      if (op.comparar) tr.append(h('td', h('input', { type: 'checkbox', checked: sel.has(l), 'aria-label': 'Selecionar para comparar', onchange: e => { e.target.checked ? sel.add(l) : sel.delete(l); tr.classList.toggle('sel', e.target.checked); botoes(); } })));
      for (const c of cols) tr.append(h('td', { class: [c.n && 'num', c.larg && 'q', fixa(c) && 'fx', c.cl?.(get(c, l), l)].filter(Boolean).join(' ') }, txt(c, l)));
      return tr;
    }), v.length > lim && h('tr', h('td', { colspan: cols.length + 1 }, h('button.bt.n', { onclick: () => { lim += 300; linhas(); } }, `Mostrar mais (${fmt(v.length - lim, 0)} restantes)`))),
    !v.length && h('tr', h('td', { colspan: cols.length + 1 }, h('div.vazio', op.vazio || (Object.values(fil).some(Boolean) ? 'Nenhuma linha passa nos filtros.' : 'Sem dados neste recorte.')))));
    cont.textContent = v.length === bruto.length ? `${fmt(bruto.length, 0)} linhas` : `${fmt(v.length, 0)} de ${fmt(bruto.length, 0)} linhas`;
    op.aoFiltrar?.(v);
  }
  function desenhar() {
    const foco = document.activeElement?.closest?.('th')?.dataset.k;
    const cab = h('tr', op.comparar && h('th', h('span.oculto', 'Comparar')), cols.map(c => {
      const o = ord.findIndex(x => x[0] === c.k), d = ord[o]?.[1];
      return h('th', { class: c.n ? 'num' : fixa(c) ? 'fx' : '', 'data-k': c.k, scope: 'col', 'aria-sort': o === 0 ? (d === 'd' ? 'descending' : 'ascending') : null, draggable: id ? 'true' : null,
        ondragstart: e => { arr = c.k; e.dataTransfer.effectAllowed = 'move'; e.dataTransfer.setData('text/plain', c.k); }, ondragover: e => { if (arr) { e.preventDefault(); e.currentTarget.classList.add('alvo'); } }, ondragleave: e => e.currentTarget.classList.remove('alvo'), ondrop: e => { e.preventDefault(); if (arr) mover(arr, c.k); arr = null; } },
      h('button', { type: 'button', 'data-dica': c.d ? (c.r + ': ' + c.d) : null, onclick: e => ordenar(c, e.shiftKey || e.ctrlKey), onkeydown: e => { if (id && e.altKey && /Arrow(Left|Right)/.test(e.key)) { e.preventDefault(); const i = cols.indexOf(c) + (e.key === 'ArrowLeft' ? -1 : 1); if (cols[i]) mover(c.k, cols[i].k); } } }, c.r ?? c.k, o >= 0 && h('span', { 'aria-hidden': 'true' }, (d === 'd' ? '↓' : '↑') + (ord.length > 1 ? o + 1 : ''))));
    }));
    trocar(caixa, h('table', op.titulo && h('caption.oculto', op.titulo), h('thead', cab, comF && h('tr.fil', op.comparar && h('th'), cols.map(c => h('th', { class: c.n ? 'num' : '' }, h('input', { value: fil[c.k] || '', placeholder: c.n ? '>= 0' : 'contém', 'aria-label': 'Filtrar ' + (c.r ?? c.k), oninput: adiar(e => { fil[c.k] = e.target.value; linhas(); }, 200) }))))), corpo));
    linhas();
    if (foco) caixa.querySelector(`th[data-k="${CSS.escape(foco)}"] button`)?.focus();
  }
  const plan = () => visiveis().map(l => cols.map(c => { const v = get(c, l); return typeof v === 'number' ? Math.round(v * 1000) / 1000 : plano(txt(c, l)); }));
  const comp = h('button.bt', { hidden: true, onclick: () => op.comparar([...sel]) });
  const botoes = () => { comp.hidden = sel.size < 2; comp.textContent = `Comparar ${sel.size} lado a lado`; };
  const e = h('div', { style: 'display:grid;gap:7px;min-width:0;grid-template-columns:minmax(0,1fr)' }, op.simples ? null : h('div.linha', cont, comp, h('span.esp'),
    h('button.bt.n', { 'aria-pressed': 'false', onclick: ev => { comF = !comF; if (!comF) fil = {}; ev.currentTarget.setAttribute('aria-pressed', comF); desenhar(); } }, 'Filtrar colunas'),
    menu('Tabela', () => [
      { r: 'Copiar', f: async () => { await navigator.clipboard.writeText([cols.map(c => c.r ?? c.k), ...plan()].map(l => l.map(v => typeof v === 'number' ? String(v).replace('.', ',') : v).join('\t')).join('\n')); avisar('Tabela copiada.'); } },
      { r: 'Baixar CSV', f: () => baixarTexto(csv(cols.map(c => c.r ?? c.k), plan()), (id || 'tabela') + '.csv', 'text/csv') },
      id && { r: 'Restaurar ordem das colunas', f: () => { cols.sort((a, b) => a.i - b.i); salvarPref('col.' + id, null); desenhar(); } },
      { r: 'Como ordenar', f: () => avisar(est.info.sistema ? 'Toque no cabeçalho para ordenar. Toque de novo para inverter.' : 'Clique no cabeçalho para ordenar. Com Shift, some critérios. Arraste o cabeçalho ou use Alt + setas para mover a coluna.') }], { c: 'n' })), caixa);
  desenhar();
  e.visiveis = visiveis; e.dados = () => ({ colunas: cols.map(c => c.r ?? c.k), linhas: plan() });
  return e;
}
export const tabSimples = (colunas, linhas, x = {}) => tabela({ colunas, linhas, simples: true, ...x });

/* Comparação lado a lado: melhor valor marcado com texto e fundo */
export function ladoALado(itens, ks, nome) {
  const ls = ks.map(k => ({ k, vs: itens.map(i => i.v?.[k]) })).filter(l => l.vs.some(v => typeof v === 'number'));
  return tabSimples([{ k: 'k', r: 'Indicador', f: k => h('span', dica(k), rot(k)) }, ...itens.map((it, i) => ({ k: 'i' + i, r: nome(it), n: 1, v: l => l.vs[i], f: (v, l) => {
    const ns = l.vs.filter(x => typeof x === 'number'); const m = METS[l.k]?.inv ? Math.min(...ns) : Math.max(...ns);
    return typeof v === 'number' && v === m && ns.length > 1 && !METS[l.k]?.cont ? h('b', { title: 'Melhor valor' }, '★ ' + valor(l.k, v)) : valor(l.k, v);
  } }))], ls, { lim: 99 });
}
export const comparar = (itens, ks, nome) => janela('Comparação lado a lado', [ladoALado(itens, ks, nome), h('p.nota', 'A estrela marca o melhor valor de cada linha. Em ERR, FAL e DRtg, menor é melhor.')], [], Math.min(1200, 340 + itens.length * 170));

export const nums = l => h('dl.nums', l.filter(Boolean).map(([k, v, s]) => h('div', h('dt', METS[k] ? dica(k) : {}, METS[k]?.r || k), h('dd', METS[k] ? valor(k, v) : v), s && h('small', s))));
export const bloco = (t, ...f) => h('section.bloco', h('header', h('h2', t), Array.isArray(f[0]?.acoes) ? h('div.linha', f.shift().acoes) : null), f);
export const vazio = (t, ...x) => h('div.vazio', h('p', t), x);
export const carga = () => h('div.carga', { role: 'status' }, h('i'), h('span.oculto', 'Carregando'));

/* Carrega, mostra erro com nova tentativa, e ignora respostas atrasadas */
export function vivo(f, ini) {
  const e = h('div', { style: 'display:grid;gap:14px;grid-template-columns:minmax(0,1fr)' }, ini === false ? null : carga()); let n = 0;
  e.ir = async (...a) => {
    const m = ++n, t = setTimeout(() => { if (m === n) e.style.opacity = '.55'; }, 180);
    try { const r = await f(...a); if (m === n) trocar(e, r); } catch (x) {
      if (m === n && x.name !== 'AbortError') { if (!(x instanceof ErroApi)) console.error(x); trocar(e, h('div.aviso.erro', h('p', x.message), h('button.bt', { onclick: () => e.ir(...a) }, 'Tentar novamente'))); }
    }
    clearTimeout(t); if (m === n) e.style.opacity = '';
  };
  return e;
}
export function guias(itens, atual, f) { // itens: [id, rótulo]
  const e = h('div.guias', { role: 'tablist' });
  const ir = k => { [...e.children].forEach((b, i) => { const s = itens[i][0] === k; b.setAttribute('aria-selected', s); b.tabIndex = s ? 0 : -1; }); f(k); };
  itens.forEach(([k, r]) => e.append(h('button', { role: 'tab', onclick: () => ir(k) }, r)));
  e.addEventListener('keydown', ev => { const i = [...e.children].indexOf(document.activeElement), d = { ArrowRight: 1, ArrowLeft: -1 }[ev.key]; if (d) { const b = e.children[(i + d + itens.length) % itens.length]; b.focus(); b.click(); } });
  e.ir = ir; if (atual) queueMicrotask(() => ir(atual)); return e;
}

/* Favoritos */
export const favs = () => pref('favoritos', []);
export const ehFav = (t, id) => favs().some(f => f.t === t && f.id === id);
export function botaoFav(t, id, nome) {
  const b = h('button.bt', { onclick: () => { const s = ehFav(t, id); salvarPref('favoritos', s ? favs().filter(f => !(f.t === t && f.id === id)) : [...favs(), { t, id, nome }]); ver(); } });
  const ver = () => { const s = ehFav(t, id); b.textContent = s ? '★ Favorito' : '☆ Favoritar'; b.setAttribute('aria-pressed', s); }; ver(); return b;
}
export async function notas(alvo, titulo) { // anotações por alvo, persistidas no banco
  const id = alvo.replace(/[^A-Za-z0-9_.-]/g, '-');
  const d = (await docs('notas')).find(x => x.id === id)?.dados || {};
  const t = h('textarea', { rows: 5, value: d.texto || '', placeholder: 'Escreva o que observou' });
  const sit = h('span.fraco', d.em ? 'Salvo em ' + quando(d.em) : '');
  const g = async () => { try { const em = new Date().toISOString(); await salvarDoc('notas', id, { ...d, titulo, alvo, texto: t.value, em }); sit.textContent = 'Salvo em ' + quando(em); } catch (e) { falhar(e); } };
  t.addEventListener('input', adiar(g, 700));
  return bloco('Anotações', campo('Suas notas sobre ' + titulo, t), sit);
}

/* Dica contextual ao passar o mouse ou focar */
export function iniciarDicas() {
  let d = null, alvo = null;
  const tirar = () => { d?.remove(); d = alvo = null; };
  const ver = e => {
    const a = e.target.closest?.('[data-dica]'); if (a === alvo) return; tirar(); if (!a) return;
    alvo = a; d = h('div', { id: 'dica', role: 'tooltip' }, a.dataset.dica); (a.closest('dialog') || document.body).append(d);
    const r = a.getBoundingClientRect(); d.style.left = Math.max(6, Math.min(r.left, innerWidth - d.offsetWidth - 6)) + 'px'; d.style.top = (r.bottom + 6 + d.offsetHeight > innerHeight ? r.top - d.offsetHeight - 6 : r.bottom + 6) + 'px';
  };
  document.addEventListener('pointerover', ver); document.addEventListener('focusin', ver); document.addEventListener('focusout', tirar); document.addEventListener('scroll', tirar, true); document.addEventListener('keydown', e => e.key === 'Escape' && tirar());
}
