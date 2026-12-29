// Gráficos em SVG: dispersão, bolhas, barras, linhas, histograma, correlação. Exporta PNG e SVG.
import { h, por, fmt, baixar, falhar, avisar, menu, tabela, janela } from './nucleo.js';

const CLARO = { cat: ['#257de0', '#f47230', '#00b894', '#f2a600', '#ee7fac', '#008a17', '#6a4ce2', '#ec4647'], tinta: '#10282c', t2: '#48646a', linha: '#d3dfdd', sup: '#ffffff', seq: ['#d8ece9', '#0b5a62'], pos: '#0b7d74', neg: '#d2591c', meio: '#d9e0df', quadra: '#7c9696' };
const ESCURO = { cat: ['#338ced', '#e76624', '#00a888', '#d28e05', '#e24d8b', '#0aac23', '#9887ef', '#eb6263'], tinta: '#e8f2f0', t2: '#a3bdbd', linha: '#2a555c', sup: '#113338', seq: ['#24525a', '#b9e937'], pos: '#4fc7b4', neg: '#f2834a', meio: '#3b5a60', quadra: '#7fa3a5' };
export const escuro = () => document.documentElement.dataset.tema === 'escuro';
export const cor = claro => (claro || !escuro() ? CLARO : ESCURO);
const rgb = x => [1, 3, 5].map(i => parseInt(x.slice(i, i + 2), 16));
export const mistura = (a, b, t) => { const x = rgb(a), y = rgb(b); t = Math.max(0, Math.min(1, t)); return '#' + x.map((v, i) => Math.round(v + (y[i] - v) * t).toString(16).padStart(2, '0')).join(''); };
export const diverge = (v, lim, c = cor()) => mistura(c.meio, v >= 0 ? c.pos : c.neg, Math.abs(v) / lim);
export const sequencia = (t, c = cor()) => mistura(c.seq[0], c.seq[1], t);

export function escala(a, b, n = 6) {
  if (!(isFinite(a) && isFinite(b))) { a = 0; b = 1; }
  if (a === b) { a -= 1; b += 1; }
  const p = 10 ** Math.floor(Math.log10((b - a) / n)), e = (b - a) / n / p, s = p * (e >= 7.1 ? 10 : e >= 3.2 ? 5 : e >= 1.5 ? 2 : 1);
  const i = Math.floor(a / s) * s, f = Math.ceil(b / s) * s, t = [];
  for (let x = i; x <= f + s / 1e6; x += s) t.push(Math.round(x / s) * s);
  return { i, f, t, d: Math.max(0, -Math.floor(Math.log10(s) + 1e-9)) };
}
let dicaEl, dicaT;
export function dicaEm(ev, linhas) {
  clearTimeout(dicaT);
  if (!linhas && ev.pointerType === 'touch' && dicaEl) { dicaT = setTimeout(() => { dicaEl?.remove(); dicaEl = null; }, 2600); return; } // no toque, a leitura continua depois de soltar
  dicaEl?.remove(); dicaEl = null;
  if (!linhas) return;
  dicaEl = h('div', { id: 'dica' }, linhas.join('\n')); (ev.target.closest?.('dialog') || document.body).append(dicaEl);
  dicaEl.style.left = Math.max(6, Math.min(ev.clientX + 14, innerWidth - dicaEl.offsetWidth - 8)) + 'px';
  dicaEl.style.top = Math.max(6, Math.min(ev.clientY + 14, innerHeight - dicaEl.offsetHeight - 8)) + 'px';
}
const texto = (x, y, s, a = {}) => h('text', { x, y, 'font-size': 12, ...a }, s);

/* g: {tipo, titulo, sub, larg, alt, xs/ys rótulos, pontos|series|barras|valores|matriz, ...} */
export function desenhar(g, claro) {
  const c = cor(claro), L = g.larg || 860, A = g.alt || 420;
  const s = h('svg.gr', { viewBox: `0 0 ${L} ${A}`, role: 'img', 'aria-label': [g.titulo, g.sub].filter(Boolean).join('. ') || 'Gráfico', xmlns: 'http://www.w3.org/2000/svg' });
  s.append(h('rect', { width: L, height: A, fill: c.sup }));
  let T = 12;
  if (g.titulo && g.comTitulo) { s.append(texto(14, 24, g.titulo, { 'font-size': 17, 'font-weight': 700, fill: c.tinta })); T = 34; if (g.sub) { s.append(texto(14, 42, g.sub, { fill: c.t2 })); T = 52; } }
  const leg = g.legenda || [];
  if (leg.length > 1) { let x = 14; T += 10; for (const l of leg) { if (l.linha) s.append(h('rect', { x, y: T - 5, width: 14, height: 3, rx: 1.5, fill: l.cor })); else s.append(h('circle', { cx: x + 6, cy: T - 4, r: 5, fill: l.cor })); s.append(texto(x + 18, T, l.r, { fill: c.t2 })); x += 34 + String(l.r).length * 6.6; if (x > L - 120) { x = 14; T += 17; } } T += 12; }
  ({ pontos: pontos, linhas: linhas, barras: barras, colunas: colunas, matriz: matriz }[g.tipo])(s, g, c, L, A, T);
  if (g.rodape && g.comTitulo) s.append(texto(14, A - 6, g.rodape, { 'font-size': 10, fill: c.t2 }));
  return s;
}
function eixos(s, c, x, y, B, rx, ry, op = {}) {
  const px = v => B.l + (v - x.i) / (x.f - x.i) * (B.r - B.l), py = v => B.b - (v - y.i) / (y.f - y.i) * (B.b - B.t);
  for (const t of y.t) { s.append(h('line', { x1: B.l, x2: B.r, y1: py(t), y2: py(t), stroke: c.linha, 'stroke-width': t === 0 ? 1.6 : 1 }), texto(B.l - 7, py(t) + 4, (op.fy || (v => fmt(v, y.d)))(t), { 'text-anchor': 'end', fill: c.t2 })); }
  const fx = op.fx || (v => fmt(v, x.d)), larg = Math.max(0, ...x.t.map(t => String(fx(t)).length)) * 6.8 + 6; let livre = -Infinity;
  if (!op.semX) for (const t of x.t) { if (op.gx) s.append(h('line', { x1: px(t), x2: px(t), y1: B.t, y2: B.b, stroke: c.linha })); if (px(t) - livre < larg) continue; livre = px(t); s.append(texto(px(t), B.b + 17, fx(t), { 'text-anchor': 'middle', fill: c.t2 })); }
  if (rx) s.append(texto((B.l + B.r) / 2, B.b + 35, rx, { 'text-anchor': 'middle', fill: c.tinta }));
  if (ry) s.append(texto(0, 0, ry, { 'text-anchor': 'middle', fill: c.tinta, transform: `translate(13 ${(B.t + B.b) / 2}) rotate(-90)` }));
  return [px, py];
}
function pontos(s, g, c, L, A, T) { // pontos: {x,y,t?,cor?,dest?,rot?,dica[],i}
  const P = g.pontos.filter(p => isFinite(p.x) && isFinite(p.y));
  const x = escala(Math.min(...P.map(p => p.x)), Math.max(...P.map(p => p.x)), 8), y = escala(Math.min(...P.map(p => p.y)), Math.max(...P.map(p => p.y)));
  if (P.every(p => Number.isInteger(p.x))) x.t = x.t.filter(Number.isInteger); // anos e idades não têm meio-termo
  const [px, py] = eixos(s, c, x, y, { l: 58, r: L - 18, t: T + 4, b: A - 50 }, g.rx, g.ry, { gx: 1, fx: g.fx });
  if (g.inverterY) { /* o rótulo do eixo já informa que menor é melhor */ }
  for (const [e, v] of [['x', g.medx], ['y', g.medy]]) if (isFinite(v)) s.append(h('line', e === 'x' ? { x1: px(v), x2: px(v), y1: T + 4, y2: A - 50, stroke: c.t2, 'stroke-dasharray': '4 4' } : { x1: 58, x2: L - 18, y1: py(v), y2: py(v), stroke: c.t2, 'stroke-dasharray': '4 4' }));
  const tm = Math.max(1, ...P.map(p => p.t || 0)), temDest = P.some(p => p.dest);
  const esc = Math.max(.5, Math.min(1, L / 700)), R = p => g.bolhas ? 3 + 13 * esc * Math.sqrt((p.t || 0) / tm) : 3 + 2.5 * esc; // pontos menores em telas estreitas
  // rótulos: a posição livre que cobre menos pontos; os pontos ficam por cima
  const caixas = [], rots = h('g'), C = P.map(p => [px(p.x), py(p.y), R(p)]);
  s.append(rots);
  for (const p of [...P].sort((a, b) => (a.dest ? 1 : 0) - (b.dest ? 1 : 0) || R(b) - R(a))) s.append(h('circle', { cx: px(p.x), cy: py(p.y), r: R(p), fill: p.cor || c.cat[0], 'fill-opacity': temDest && !p.dest ? .28 : .82, stroke: p.dest ? c.tinta : c.sup, 'stroke-width': p.dest ? 2.2 : 1.5, 'data-i': p.i ?? '', ...dicas(p.dica) }));
  for (const p of P.filter(p => p.rot).sort((a, b) => (b.dest ? 1 : 0) - (a.dest ? 1 : 0))) {
    const w = largura(p.rot, p.dest), r = R(p), k = r * .7 + 3; let m = null;
    for (const [dx, dy, an] of [[r + 4, 4, 'start'], [-r - 4, 4, 'end'], [0, -r - 5, 'middle'], [0, r + 13, 'middle'], [k, -k, 'start'], [k, k + 8, 'start'], [-k, -k, 'end'], [-k, k + 8, 'end']]) {
      const X = px(p.x) + dx, Y = py(p.y) + dy, b = [an === 'start' ? X : an === 'end' ? X - w : X - w / 2, Y - 11, w, 14];
      if (b[0] < 58 || b[0] + w > L - 4 || b[1] < T || caixas.some(q => b[0] < q[0] + q[2] && q[0] < b[0] + b[2] && b[1] < q[1] + q[3] && q[1] < b[1] + b[3])) continue;
      const n = C.filter(([x, y, r]) => x + r > b[0] && x - r < b[0] + w && y + r > b[1] + 1 && y - r < b[1] + b[3]).length;
      if (!m || n < m.n) m = { n, X, Y, an, b }; if (!n) break;
    }
    if (m && (m.n < (P.length > 40 ? 1 : 3) || p.dest)) { caixas.push(m.b); rots.append(texto(m.X, m.Y, p.rot, { 'text-anchor': m.an, fill: c.tinta, 'font-weight': p.dest ? 650 : 400, stroke: c.sup, 'stroke-width': 3, 'paint-order': 'stroke' })); }
  }
}
let regua = null;
const largura = (t, forte) => { regua ||= document.createElement('canvas').getContext('2d'); regua.font = `${forte ? 650 : 400} 12px ${getComputedStyle(document.body).fontFamily}`; return regua.measureText(t).width + 2; };
export const dicas = d => d ? { onpointerdown: e => dicaEm(e, d), onpointermove: e => dicaEm(e, d), onpointerleave: e => dicaEm(e, null) } : {};
function linhas(s, g, c, L, A, T) { // series: {r,cor,p:[{x,y,dica}],faixa:[{x,a,b}],trac}
  const todos = g.series.flatMap(z => z.p.map(p => p.y).concat((z.faixa || []).flatMap(f => [f.a, f.b]))).filter(Number.isFinite), xs = g.series.flatMap(z => z.p.map(p => p.x).concat((z.faixa || []).map(f => f.x)));
  const y = g.y ? { ...escala(...g.y), i: g.y[0], f: g.y[1] } : escala(Math.min(...todos, g.zero ? 0 : Infinity), Math.max(...todos, g.zero ? 0 : -Infinity));
  if (g.y) y.t = y.t.filter(t => t >= y.i && t <= y.f);
  const mi = g.x?.[0] ?? Math.min(...xs), ma = g.x?.[1] ?? Math.max(...xs);
  const x = { i: mi, f: ma === mi ? mi + 1 : ma, t: g.xt ? g.xt.map(t => t.v ?? t) : escala(mi, ma, 9).t.filter(t => t >= mi && t <= ma && (Number.isInteger(t) || !xs.every(Number.isInteger))), d: 0 };
  const rs = g.rotFim !== false && g.series.length > 1 && g.series.length <= 4 ? 100 : 18;
  const B = { l: 58, r: L - rs, t: T + 4, b: A - (g.rx ? 50 : 32) };
  const mapa = g.xt?.[0]?.r ? new Map(g.xt.map(t => [t.v, t.r])) : null;
  const [px, py] = eixos(s, c, x, y, B, g.rx, g.ry, { fx: mapa ? v => mapa.get(v) : g.fx, fy: g.fy });
  if (g.ref !== undefined) s.append(h('line', { x1: B.l, x2: B.r, y1: py(g.ref), y2: py(g.ref), stroke: c.t2, 'stroke-dasharray': '4 4' }));
  for (const f of g.series) if (f.faixa?.length > 1) s.append(h('path', { d: 'M' + f.faixa.map(p => px(p.x) + ' ' + py(p.b)).join('L') + 'L' + [...f.faixa].reverse().map(p => px(p.x) + ' ' + py(p.a)).join('L') + 'Z', fill: f.cor, 'fill-opacity': .17 }));
  const fins = [];
  for (const f of g.series) {
    let d = '', cont = false;
    for (const p of f.p) { if (!Number.isFinite(p.y)) { cont = false; continue; } d += (cont ? 'L' : 'M') + px(p.x).toFixed(1) + ' ' + py(p.y).toFixed(1); cont = true; }
    s.append(h('path', { d, fill: 'none', stroke: f.cor, 'stroke-width': 2, 'stroke-linejoin': 'round', 'stroke-dasharray': f.trac ? '6 5' : null }));
    if (g.marcas !== false && f.p.length < 40) for (const p of f.p) if (Number.isFinite(p.y)) s.append(h('circle', { cx: px(p.x), cy: py(p.y), r: 4, fill: f.cor, stroke: c.sup, 'stroke-width': 1.5 }));
    const u = [...f.p].reverse().find(p => Number.isFinite(p.y)); if (u && rs > 50) fins.push([py(u.y), f]);
  }
  fins.sort((a, b) => a[0] - b[0]); let ant = -99; for (const [Y, f] of fins) { const q = Math.max(Y, ant + 14); ant = q; s.append(texto(B.r + 8, q + 4, f.r.length > 15 ? f.r.slice(0, 14) + '…' : f.r, { fill: c.tinta })); }
  const guia = h('line', { y1: B.t, y2: B.b, stroke: c.t2, visibility: 'hidden' });
  const ux = [...new Set(xs)].sort((a, b) => a - b);
  const aX = e => { const r = s.getBoundingClientRect(); return x.i + ((e.clientX - r.left) / r.width * L - B.l) / (B.r - B.l) * (x.f - x.i); };
  const cap = h('rect', { x: B.l, y: B.t, width: B.r - B.l, height: B.b - B.t, fill: 'transparent', onpointerdown: e => ler(e), onpointermove: e => ler(e), onpointerleave: e => { guia.setAttribute('visibility', 'hidden'); dicaEm(e, null); } });
  function ler(e) {
    const v = aX(e), n = ux.reduce((a, b) => Math.abs(b - v) < Math.abs(a - v) ? b : a, ux[0]);
    guia.setAttribute('x1', px(n)); guia.setAttribute('x2', px(n)); guia.setAttribute('visibility', 'visible');
    const l = g.series.map(f => { let p = f.p.find(p => p.x === n); if (!p && g.degrau) for (const q of f.p) if (q.x <= n) p = q; return p && Number.isFinite(p.y) ? (f.r ? f.r + ': ' : '') + (p.dica || (g.fv || (v => fmt(v)))(p.y)) : null; }).filter(Boolean);
    dicaEm(e, [g.fdx ? g.fdx(n) : mapa?.get(n) || (g.fx || (v => fmt(v, 0)))(n), ...l]);
  }
  s.append(guia, cap);
  if (g.aoSelecionar) { // arrastar escolhe um intervalo no eixo X
    let a = null; const fx = h('rect', { y: B.t, height: B.b - B.t, fill: c.pos, 'fill-opacity': .18, visibility: 'hidden', 'pointer-events': 'none' }); s.append(fx);
    const pinta = (u, v) => { fx.setAttribute('x', px(Math.min(u, v))); fx.setAttribute('width', Math.abs(px(v) - px(u))); fx.setAttribute('visibility', 'visible'); };
    if (g.sel) pinta(...g.sel);
    cap.style.touchAction = 'none'; cap.style.cursor = 'crosshair';
    cap.addEventListener('pointerdown', e => { a = aX(e); cap.setPointerCapture(e.pointerId); });
    cap.addEventListener('pointermove', e => { if (a !== null) pinta(a, Math.max(x.i, Math.min(x.f, aX(e)))); });
    cap.addEventListener('pointerup', e => { const b = Math.max(x.i, Math.min(x.f, aX(e))); if (a !== null && Math.abs(px(b) - px(a)) > 6) g.aoSelecionar(Math.min(a, b), Math.max(a, b)); a = null; });
  }
}
function barras(s, g, c, L, A, T) { // horizontais: {r, v, cor?, dica, dest}
  const B = g.barras, vs = B.map(b => b.v), x = escala(Math.min(0, ...vs), Math.max(0, ...vs), 7), e = Math.min(220, 24 + Math.max(...B.map(b => String(b.r).length)) * 6.6);
  const X = v => e + (v - x.i) / (x.f - x.i) * (L - e - 62), alt = (A - T - (g.rx ? 40 : 22)) / B.length, z = X(0);
  for (const t of x.t) s.append(h('line', { x1: X(t), x2: X(t), y1: T, y2: T + alt * B.length, stroke: c.linha }), texto(X(t), T + alt * B.length + 15, fmt(t, x.d), { 'text-anchor': 'middle', fill: c.t2, 'font-size': 11 }));
  B.forEach((b, i) => {
    const y = T + i * alt + alt * .14, a = Math.min(alt * .72, 24), w = Math.max(1, Math.abs(X(b.v) - z)), r = Math.min(4, w, a / 2), p = b.v >= 0;
    s.append(h('path', { d: p ? `M${z} ${y}h${w - r}a${r} ${r} 0 0 1 ${r} ${r}v${a - 2 * r}a${r} ${r} 0 0 1 ${-r} ${r}h${r - w}z` : `M${z} ${y}h${r - w}a${r} ${r} 0 0 0 ${-r} ${r}v${a - 2 * r}a${r} ${r} 0 0 0 ${r} ${r}h${w - r}z`, fill: b.cor || c.cat[0], 'data-i': b.i ?? '', 'fill-opacity': B.some(q => q.dest) && !b.dest ? .45 : 1, ...dicas(b.dica || [b.r, (g.fv || fmt)(b.v)]) }),
      texto(e - 8, y + a / 2 + 4, b.r, { 'text-anchor': 'end', fill: c.tinta, 'font-weight': b.dest ? 700 : 400 }), texto(p ? X(b.v) + 6 : X(b.v) - 6, y + a / 2 + 4, (g.fv || fmt)(b.v), { fill: c.tinta, 'text-anchor': p ? 'start' : 'end' }));
  });
  if (g.rx) s.append(texto((e + L) / 2, A - 6, g.rx, { 'text-anchor': 'middle', fill: c.tinta }));
}
function colunas(s, g, c, L, A, T) { // verticais: {r, v, cor, dica}
  const B = g.barras, y = escala(0, Math.max(...B.map(b => b.v), g.max || 0)), q = { l: 58, r: L - 14, t: T + 6, b: A - (g.rx ? 50 : 32) }, w = (q.r - q.l) / B.length;
  const [, py] = eixos(s, c, { i: 0, f: 1, t: [], d: 0 }, y, q, g.rx, g.ry);
  const passo = Math.ceil(B.length * Math.max(...B.map(b => String(b.r).length)) * 7 / (q.r - q.l));
  B.forEach((b, i) => { const x = q.l + i * w + 1, H = q.b - py(b.v), W = Math.min(w - 2, 60), X = x + (w - 2 - W) / 2, r = Math.min(4, H, W / 2); if (H > 0) s.append(h('path', { d: `M${X} ${q.b}v${r - H}a${r} ${r} 0 0 1 ${r} ${-r}h${W - 2 * r}a${r} ${r} 0 0 1 ${r} ${r}v${H - r}z`, fill: b.cor || c.cat[0] })); s.append(h('rect', { x, y: q.t, width: w, height: q.b - q.t, fill: 'transparent', ...dicas(b.dica || [b.r, (g.fv || fmt)(b.v)]) })); if (i % passo === 0) s.append(texto(x + w / 2, q.b + 17, b.r, { 'text-anchor': 'middle', fill: c.t2 })); if (B.length <= 12) s.append(texto(x + w / 2, q.b - H - 5, (g.fv || fmt)(b.v), { 'text-anchor': 'middle', fill: c.tinta })); });
}
function matriz(s, g, c, L, A, T) { // correlação
  const n = g.nomes.length, e = 120, t = Math.min((L - e - 20) / n, (A - T - 70) / n);
  g.nomes.forEach((r, i) => { s.append(texto(e - 8, T + t * (i + .5) + 4, r, { 'text-anchor': 'end', fill: c.tinta }), texto(0, 0, r, { fill: c.tinta, transform: `translate(${e + t * (i + .5)} ${T + n * t + 14}) rotate(28)` }));
    g.nomes.forEach((q, j) => { const v = g.m[i][j]; s.append(h('rect', { x: e + j * t + 1, y: T + i * t + 1, width: t - 2, height: t - 2, rx: 2, fill: v === null ? c.sup : diverge(v, 1, c), ...dicas([`${r} × ${q}`, 'r = ' + fmt(v, 2)]) })); if (t > 30 && v !== null) s.append(texto(e + (j + .5) * t, T + (i + .5) * t + 4, fmt(v, 2), { 'text-anchor': 'middle', fill: Math.abs(v) > .62 && !escuro() ? '#fff' : c.tinta, 'font-size': Math.min(12, t / 3.4), 'pointer-events': 'none' })); }); });
}

export function correlacao(a, b) { let n = 0, x = 0, y = 0, xx = 0, yy = 0, xy = 0; a.forEach((u, i) => { const v = b[i]; if (Number.isFinite(u) && Number.isFinite(v)) { n++; x += u; y += v; xx += u * u; yy += v * v; xy += u * v; } }); const d = Math.sqrt((n * xx - x * x) * (n * yy - y * y)); return n > 2 && d ? (n * xy - x * y) / d : null; }

/* Exportação: SVG autônomo e PNG em 2× */
export function svgTexto(s) {
  const x = s.cloneNode(true); x.setAttribute('xmlns', 'http://www.w3.org/2000/svg'); x.removeAttribute('class');
  const [, , w, a] = x.getAttribute('viewBox').split(' ').map(Number); x.setAttribute('width', w); x.setAttribute('height', a); x.setAttribute('font-family', 'Archivo, "Segoe UI", Arial, sans-serif');
  return new XMLSerializer().serializeToString(x);
}
export function paraPNG(s, k = 2) {
  return new Promise((ok, no) => {
    const [, , w, a] = s.getAttribute('viewBox').split(' ').map(Number), i = new Image();
    i.onload = () => { const q = document.createElement('canvas'); q.width = w * k; q.height = a * k; const g = q.getContext('2d'); g.fillStyle = '#fff'; g.fillRect(0, 0, q.width, q.height); g.drawImage(i, 0, 0, q.width, q.height); ok(q.toDataURL('image/png')); };
    i.onerror = () => no(new Error('O gráfico não pôde ser convertido em imagem.'));
    i.src = 'data:image/svg+xml;charset=utf-8,' + encodeURIComponent(svgTexto(s));
  });
}
export const dataBlob = u => { const [m, b] = u.split(','); return new Blob([Uint8Array.from(atob(b), c => c.charCodeAt(0))], { type: /:(.*?);/.exec(m)[1] }); };
export function menuImagem(fSvg, nome, extra = []) {
  return menu('Exportar', [
    { r: 'Imagem PNG', f: async () => baixar(dataBlob(await paraPNG(fSvg())), nome + '.png') },
    { r: 'Vetor SVG', f: () => baixar(new Blob([svgTexto(fSvg())], { type: 'image/svg+xml' }), nome + '.svg') }, ...extra], { c: 'n' });
}
/* Quadro com gráfico, exportação e tabela equivalente */
export function quadro(g, op = {}) {
  const nome = (op.nome || g.titulo || 'grafico').normalize('NFD').replace(/[^\w ]/g, '').trim().replace(/\s+/g, '-').toLowerCase();
  const fig = h('figure', { style: 'min-width:0' }, desenhar(g)); let w0 = 0; // redesenha na largura real: o texto não encolhe
  new ResizeObserver(([x]) => { const w = Math.round(x.contentRect.width); if (w > 60 && Math.abs(w - w0) > 8) { w0 = w; fig.replaceChildren(desenhar({ ...g, larg: Math.max(300, w) })); } }).observe(fig);
  const cab = op.semMenu ? null : h('div.linha', { style: 'justify-content:flex-end' }, op.tab && h('button.bt.n', { onclick: () => janela(g.titulo || 'Dados do gráfico', tabela({ ...op.tab, alto: '60dvh' }), [], 900) }, 'Ver tabela'), menuImagem(() => desenhar({ ...g, comTitulo: true }, true), nome));
  const e = h('div', { style: 'display:grid;gap:4px;grid-template-columns:minmax(0,1fr)' }, cab, fig); e.g = g; e.png = () => paraPNG(desenhar({ ...g, comTitulo: false }, true)); return e;
}
