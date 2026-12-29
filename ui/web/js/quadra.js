// Meia quadra proporcional. Coordenadas em décimos de pé, aro em (0,0).
import { h, fmt, sinal, trocar, dataBR, relogio, eq } from './nucleo.js';
import { cor, diverge, sequencia, dicaEm, dicas, mistura } from './graf.js';

export const ZONAS = ['Área restrita', 'Garrafão', 'Meia distância esq.', 'Meia distância central', 'Meia distância dir.', 'Canto de 3 esq.', 'Canto de 3 dir.', 'Ala de 3 esq.', 'Topo de 3', 'Ala de 3 dir.', 'Além do meio da quadra'];
export const MODOS = { zonas: 'Regiões', pontos: 'Pontos', volume: 'Volume', freq: 'Frequência', efic: 'Eficiência × posição', ppt: 'Pontos por tentativa', ajust: 'Eficiência ajustada' };
const deTres = (x, y) => (y <= 92 ? Math.abs(x) >= 220 : Math.hypot(x, y) >= 237.5);
export function zonaDe(x, y, tres = deTres(x, y)) { // mesma regra de internal/base/zonas.go
  if (y > 417) return ZONAS[10];
  const a = Math.atan2(x, Math.max(y, .001)) * 180 / Math.PI;
  if (tres) return y <= 92 ? (x < 0 ? ZONAS[5] : ZONAS[6]) : a < -25 ? ZONAS[7] : a > 25 ? ZONAS[9] : ZONAS[8];
  if (Math.hypot(x, y) <= 40) return ZONAS[0];
  if (Math.abs(x) <= 80 && y <= 137.5) return ZONAS[1];
  return a < -30 ? ZONAS[2] : a > 30 ? ZONAS[4] : ZONAS[3];
}
let faixas;
function regioes() { // cada região como faixas horizontais, para clique exato
  if (faixas) return faixas;
  faixas = {}; const p = 5;
  for (let y = -52.5; y < 417; y += p) { let z = null, i = -250; for (let x = -250; x <= 250; x += p) { const q = x < 250 ? zonaDe(x + p / 2, y + p / 2) : null; if (q !== z) { if (z) (faixas[z] ||= []).push([i, y, x - i, p]); z = q; i = x; } } }
  return faixas;
}
const CENTRO = { 'Área restrita': [0, 8], 'Garrafão': [0, 92], 'Meia distância esq.': [-150, 60], 'Meia distância central': [0, 185], 'Meia distância dir.': [150, 60], 'Canto de 3 esq.': [-222, 118], 'Canto de 3 dir.': [222, 118], 'Ala de 3 esq.': [-185, 215], 'Topo de 3': [0, 285], 'Ala de 3 dir.': [185, 215] };
const Y = y => 367.5 - y; // tela: linha de fundo embaixo
export function linhasQuadra(c) {
  const a = { fill: 'none', stroke: c.quadra, 'stroke-width': 2 };
  return h('g', { 'pointer-events': 'none' }, h('rect', { x: -250, y: Y(367), width: 500, height: 419.5, ...a }),
    h('rect', { x: -80, y: Y(137.5), width: 160, height: 190, ...a }), h('rect', { x: -60, y: Y(137.5), width: 120, height: 190, ...a, 'stroke-width': 1 }),
    h('path', { d: `M-60 ${Y(137.5)}A60 60 0 0 1 60 ${Y(137.5)}`, ...a }), h('path', { d: `M-60 ${Y(137.5)}A60 60 0 0 0 60 ${Y(137.5)}`, ...a, 'stroke-dasharray': '8 7' }),
    h('path', { d: `M-40 ${Y(-12.5)}V${Y(0)}A40 40 0 0 1 40 ${Y(0)}V${Y(-12.5)}`, ...a }), h('line', { x1: -30, x2: 30, y1: Y(-12.5), y2: Y(-12.5), ...a, 'stroke-width': 3 }), h('circle', { cx: 0, cy: Y(0), r: 7.5, ...a, 'stroke-width': 2.5 }),
    h('path', { d: `M-220 ${Y(-52.5)}V${Y(89.5)}A237.5 237.5 0 0 1 220 ${Y(89.5)}V${Y(-52.5)}`, ...a }));
}
const HEX = 13;
export function hexagonos(pts) {
  const m = new Map(), dx = HEX * 2 * Math.sin(Math.PI / 3), dy = HEX * 1.5;
  for (const p of pts) {
    if (!p.loc || p.y > 367) continue;
    let py = p.y / dy, pj = Math.round(py), px = p.x / dx - (pj & 1) / 2, pi = Math.round(px); const q = py - pj;
    if (Math.abs(q) * 3 > 1) { const px1 = px - pi, pi2 = pi + (px < pi ? -1 : 1) / 2, pj2 = pj + (py < pj ? -1 : 1), px2 = px - pi2, py2 = py - pj2; if (px1 * px1 + q * q > px2 * px2 + py2 * py2) { pi = pi2 + (pj & 1 ? 1 : -1) / 2; pj = pj2; } }
    const k = pi + ',' + pj, c = m.get(k) || { x: (pi + (pj & 1) / 2) * dx, y: pj * dy, n: 0, c: 0, pts: 0, xp: 0, nx: 0 }; c.n++; if (p.made) { c.c++; c.pts += p.val; } if (p.xp !== null && p.xp !== undefined) { c.xp += p.xp; c.nx++; } m.set(k, c);
  }
  return [...m.values()];
}
const hex = (x, y, r) => 'M' + [0, 1, 2, 3, 4, 5].map(i => { const a = Math.PI / 3 * i; return (x + Math.sin(a) * r).toFixed(1) + ' ' + (y - Math.cos(a) * r).toFixed(1); }).join('L') + 'Z';

/* op: pontos, zonas, modo, sel:{zona}|{ret:[x1,y1,x2,y2]}, aoSelecionar(sel|null), claro, titulo */
export function quadra(op) {
  const c = cor(op.claro), s = h('svg.qd', { viewBox: op.titulo ? '-256 -34 512 460' : '-256 -5 512 431', role: 'img', 'aria-label': `Mapa de arremessos, ${op.pontos.length} tentativas`, 'font-family': 'Archivo, "Segoe UI", sans-serif' });
  s.append(h('rect', { x: -256, y: op.titulo ? -34 : -5, width: 512, height: 470, fill: c.sup }));
  const Z = Object.fromEntries((op.zonas || []).map(z => [z.zona, z])), modo = op.modo || 'zonas', nT = Math.max(1, op.pontos.length);
  const dz = z => { const q = Z[z]; return q && q.t ? [z, `${q.c} de ${q.t} (${fmt(q.fg)}%), ${fmt(q.freq)}% das tentativas`, q.xfg !== null ? `Esperado ${fmt(q.xfg)}%, diferença ${sinal(q.dif)} p.p.` : 'Sem estimativa de acerto esperado', q.paresT ? `Posição: ${fmt(q.pares)}% em ${fmt(q.paresT, 0)} tentativas` : 'Sem referência', q.pequena ? 'Amostra pequena' : ''].filter(Boolean) : [z, 'Nenhuma tentativa']; };
  if (modo === 'zonas' || modo === 'ajust') {
    for (const [z, fs] of Object.entries(regioes())) {
      const q = Z[z], v = q && q.t && q.paresT ? (modo === 'ajust' ? q.ajustado : q.fg) - q.pares : null;
      const g = h('g', { fill: v === null ? c.sup : diverge(v, 12, c), opacity: q?.pequena ? .4 : .85, 'shape-rendering': 'crispEdges', onpointermove: e => dicaEm(e, dz(z)), onpointerleave: e => dicaEm(e, null) }, fs.map(([x, y, w, a]) => h('rect', { x, y: Y(y + a), width: w, height: a + .4 })));
      if (op.sel?.zona && op.sel.zona !== z) g.setAttribute('opacity', .3);
      s.append(g);
    }
    s.append(linhasQuadra(c));
    for (const [z, [x, y]] of Object.entries(CENTRO)) { const q = Z[z]; if (!q?.t) continue; const p = modo === 'ajust' ? q.ajustado : q.fg; s.append(h('g', { 'pointer-events': 'none', 'text-anchor': 'middle', fill: c.tinta, stroke: c.sup, 'stroke-width': 3.5, 'paint-order': 'stroke', 'font-size': 14 }, h('text', { x, y: Y(y), 'font-weight': 700 }, fmt(p, 1) + '%'), h('text', { x, y: Y(y) + 15, 'font-size': 11.5 }, `${q.c}/${q.t}`))); }
  } else {
    s.append(linhasQuadra(c)); const cam = h('g'); s.append(cam);
    if (modo === 'pontos') for (const p of op.pontos) { if (!p.loc || p.y > 367) continue; const a = { onpointerdown: e => dicaEm(e, dl(p)), onpointermove: e => dicaEm(e, dl(p)), onpointerleave: e => dicaEm(e, null) }; cam.append(p.made ? h('circle', { cx: p.x, cy: Y(p.y), r: 4.6, fill: c.pos, 'fill-opacity': .8, stroke: c.sup, 'stroke-width': .8, ...a }) : h('path', { d: `M${p.x - 3.6} ${Y(p.y) - 3.6}l7.2 7.2m0 -7.2l-7.2 7.2`, stroke: c.neg, 'stroke-width': 1.9, 'stroke-opacity': .8, ...a })); }
    else {
      const hs = hexagonos(op.pontos), mx = Math.max(1, ...hs.map(b => b.n).sort((a, b) => b - a).slice(Math.min(2, hs.length - 1), 3));
      for (const b of hs) {
        const f = Math.sqrt(Math.min(1, b.n / mx)), r = modo === 'volume' || modo === 'freq' ? HEX - 1 : 4 + (HEX - 5) * f;
        const corh = modo === 'volume' || modo === 'freq' ? sequencia(f, c) : modo === 'ppt' ? diverge(b.pts / b.n - 1.08, .6, c) : b.nx ? diverge((b.c / b.n - b.xp / b.nx) * 100, 18, c) : c.meio;
        cam.append(h('path', { d: hex(b.x, Y(b.y), r), fill: corh, ...dicas([`${b.c} de ${b.n} (${fmt(b.c / b.n * 100)}%)`, `${fmt(b.n / nT * 100)}% das tentativas`, `${fmt(b.pts / b.n, 2)} ponto por tentativa`, b.nx ? `Esperado ${fmt(b.xp / b.nx * 100)}%` : 'Sem estimativa']) }));
      }
    }
  }
  if (op.sel?.ret) { const [a, b, d, e] = op.sel.ret; s.append(h('rect', { x: Math.min(a, d), y: Y(Math.max(b, e)), width: Math.abs(d - a), height: Math.abs(e - b), fill: c.tinta, 'fill-opacity': .08, stroke: c.tinta, 'stroke-width': 2, 'stroke-dasharray': '6 4', 'pointer-events': 'none' })); }
  if (op.aoSelecionar) {
    let i = null; const cx = h('rect', { fill: c.tinta, 'fill-opacity': .1, stroke: c.tinta, 'stroke-width': 1.5, visibility: 'hidden', 'pointer-events': 'none' }); s.append(cx); s.style.cursor = 'crosshair';
    const pt = e => { const p = new DOMPoint(e.clientX, e.clientY).matrixTransform(s.getScreenCTM().inverse()); return [Math.max(-250, Math.min(250, p.x)), Math.max(-52.5, Math.min(367, 367.5 - p.y))]; };
    s.addEventListener('pointerdown', e => { if (e.button) return; i = pt(e); s.setPointerCapture(e.pointerId); });
    s.addEventListener('pointermove', e => { if (!i) return; const [x, y] = pt(e); cx.setAttribute('x', Math.min(x, i[0])); cx.setAttribute('y', Y(Math.max(y, i[1]))); cx.setAttribute('width', Math.abs(x - i[0])); cx.setAttribute('height', Math.abs(y - i[1])); cx.setAttribute('visibility', 'visible'); });
    s.addEventListener('pointerup', e => { if (!i) return; const [x, y] = pt(e), a = i; i = null; dicaEm(e, null); if (Math.abs(x - a[0]) > 12 && Math.abs(y - a[1]) > 12) op.aoSelecionar({ ret: [Math.min(x, a[0]), Math.min(y, a[1]), Math.max(x, a[0]), Math.max(y, a[1])].map(Math.round) }); else { const z = zonaDe(x, y); op.aoSelecionar(op.sel?.zona === z ? null : { zona: z }); } });
  }
  if (op.titulo) s.append(h('rect', { x: -256, y: -34, width: 512, height: 29, fill: c.sup }), h('text', { x: -248, y: -14, 'font-size': 15, 'font-weight': 700, fill: c.tinta }, op.titulo));
  return s;
}
const dl = p => [`${p.made ? 'Convertido' : 'Errado'}: ${p.fin}, ${p.val} pontos, ${p.dist} pés`, `${dataBR(p.data)}, ${p.per > 4 ? 'prorrogação ' + (p.per - 4) : p.per + 'º quarto'} a ${relogio(p.rel)}`, p.xp !== null && p.xp !== undefined ? `Chance esperada ${fmt(p.xp * 100)}%` : ''].filter(Boolean);
export function legendaQuadra(modo) {
  const c = cor(), r = (a, b, m) => h('i.rampa', { style: `background:linear-gradient(90deg,${a},${m ? m + ',' : ''}${b})` });
  const t = { zonas: ['Abaixo da posição', r(c.neg, c.pos, c.meio), 'Acima da posição. Clareza menor indica amostra pequena.'], ajust: ['Abaixo da posição', r(c.neg, c.pos, c.meio), 'Acima. Taxa puxada para a dos pares por 25 tentativas equivalentes.'], pontos: [h('i', { style: `background:${c.pos};border-radius:50%` }), 'Convertido', h('svg', { width: 11, height: 11, viewBox: '0 0 11 11', 'aria-hidden': 'true' }, h('path', { d: 'M1.5 1.5L9.5 9.5M9.5 1.5L1.5 9.5', stroke: c.neg, 'stroke-width': 2.4 })), 'Errado'], volume: ['Menos', r(c.seq[0], c.seq[1]), 'Mais tentativas'], freq: ['Menor', r(c.seq[0], c.seq[1]), 'Maior parcela das tentativas'], efic: ['Abaixo do esperado', r(c.neg, c.pos, c.meio), 'Acima. Tamanho indica volume.'], ppt: ['Menos de 1,08', r(c.neg, c.pos, c.meio), 'Mais pontos por tentativa. Tamanho indica volume.'] }[modo];
  return h('div.leg', h('span', t));
}
