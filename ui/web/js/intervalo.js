// Cálculo do intervalo selecionado na central pós-jogo. Sem DOM, para ser testado isolado.
export const abs = (per, rel) => per <= 4 ? (per - 1) * 720 + 720 - rel : 2880 + (per - 5) * 300 + 300 - rel;
export const fimDe = n => n <= 4 ? n * 720 : 2880 + (n - 4) * 300;
export const perDe = s => s < 2880 ? Math.floor(s / 720) + 1 : 5 + Math.floor((s - 2880) / 300);
export const relDe = (s, per = perDe(s)) => per <= 4 ? per * 720 - s : 2880 + (per - 4) * 300 - s;
export const dentro = (x, i) => !i || (abs(x.per, x.rel) >= i[0] && abs(x.per, x.rel) <= i[1]);
const sn = s => s.normalize('NFD').replace(/[\u0300-\u036f]/g, '').toLowerCase();

/* Refaz o box score do trecho a partir dos lances; assistências pelo texto do lance. */
export function boxDe(d, i) {
  const m = new Map(d.box.map(b => [b.pid, { pid: b.pid, nome: b.nome, time: b.time, titular: b.titular, seg: 0, pts: 0, fgm: 0, fga: 0, fg3m: 0, fg3a: 0, ftm: 0, fta: 0, reb: 0, ast: 0, stl: 0, blk: 0, tov: 0, pf: 0 }]));
  for (const t of d.trechos) { const a = Math.max(i[0], abs(t.per, t.ini)), b = Math.min(i[1], abs(t.per, t.fim)); if (b > a) for (const p of [...t.casa, ...t.fora]) if (m.has(p)) m.get(p).seg += b - a; }
  for (const l of d.lances) {
    if (!dentro(l, i)) continue; const x = m.get(l.pid), ds = l.desc || ''; 
    if (x) {
      const tres = /3PT/.test(ds);
      if (l.tipo === 'made_shot') { x.fgm++; x.fga++; x.pts += tres ? 3 : 2; if (tres) { x.fg3m++; x.fg3a++; } }
      if (l.tipo === 'missed_shot') { x.fga++; if (tres) x.fg3a++; }
      if (l.tipo === 'free_throw') { x.fta++; if (!/^MISS/.test(ds)) { x.ftm++; x.pts++; } }
      if (l.tipo === 'rebound') x.reb++;
      if (l.tipo === 'turnover') x.tov++;
      if (l.tipo === 'foul' && !/T\.FOUL|Technical/i.test(ds + l.sub)) x.pf++;
      if (/ STEAL \(/.test(ds)) x.stl++;
      if (/ BLOCK \(/.test(ds)) x.blk++;
    }
    const as = l.tipo === 'made_shot' && /\(([^()]+?) \d+ AST\)/.exec(ds);
    if (as) { const n = sn(as[1]), c = [...m.values()].filter(y => y.time === l.time && y.pid !== l.pid && (sn(y.nome).endsWith(n) || sn(y.nome).replace(/ (jr\.?|sr\.?|i{2,3}|iv)$/, '').endsWith(n.replace(/ (jr\.?|sr\.?|i{2,3}|iv)$/, '')))); const q = c.length > 1 ? c.filter(y => emQuadra(d, l, y.pid)) : c; if (q.length) q[0].ast++; }
  }
  return [...m.values()].filter(x => x.seg || x.pts || x.fga || x.reb);
}
const emQuadra = (d, l, pid) => { const s = abs(l.per, l.rel); return d.trechos.some(t => t.per === l.per && abs(t.per, t.ini) <= s && abs(t.per, t.fim) >= s && (t.casa.includes(pid) || t.fora.includes(pid))); };
export function placarEm(d, i) { // pontos de cada equipe dentro do intervalo
  let c = 0, f = 0; for (const l of d.lances) if (dentro(l, i)) { const p = l.tipo === 'made_shot' ? (/3PT/.test(l.desc) ? 3 : 2) : l.tipo === 'free_throw' && !/^MISS/.test(l.desc) ? 1 : 0; if (l.time === d.jogo.casa) c += p; else f += p; } return [c, f];
}
export function trechosEm(d, i) {
  return d.trechos.map(t => { const a = abs(t.per, t.ini), b = abs(t.per, t.fim); if (!i) return { ...t, a, b }; const x = Math.max(a, i[0]), y = Math.min(b, i[1]); if (y <= x) return null; if (x === a && y === b) return { ...t, a, b }; const [pc, pf] = placarEm({ jogo: d.jogo, lances: d.lances.filter(l => l.per === t.per && (abs(l.per, l.rel) > x || x === i[0]) && abs(l.per, l.rel) <= y) }, [x, y]); return { ...t, a: x, b: y, pc, pf, posses: null, parcial: true }; }).filter(Boolean);
}
