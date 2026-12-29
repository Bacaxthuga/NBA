import { h, api, pedir, est, eq, foto, logo, linkJ, linkT, fmt, sinal, valor, rot, dica, METS, INDISP, nomeTemp, bloco, vazio, tabela, tabSimples, nums, segs, opcoes, campo, numero, vivo, comparar, trocar, selTime, selAtleta, atletas, falhar, pref, salvarPref } from './nucleo.js';
import { quadro, cor } from './graf.js';
import { MODO, GRUPOS, tabFormacoes } from './pg_jogador.js';
import { moduloArremessos } from './arremessos.js';
import { novaQuery } from './app.js';

export async function estatisticas({ q, sinal: s }) {
  const st = { modo: q.get('modo') || 'jogo', g: q.get('g') || 'Tradicional', min: null, pos: q.get('pos') || '', time: q.get('time') || '', ver: q.get('ver') || 'tabela' };
  let d = await pedir('tabela', { modo: st.modo }, s);
  const maxJ = Math.max(1, ...d.linhas.map(l => l.v.j || 0)); st.min = q.get('min') !== null ? +q.get('min') : Math.round(maxJ * 12);
  const a = h('div.pag');
  const filtra = () => d.linhas.filter(l => (l.v.mint || 0) >= st.min && (!st.pos || l.pos === st.pos) && (!st.time || l.times.includes(+st.time)));
  const pinta = () => {
    const l = filtra(); novaQuery({ modo: st.modo === 'jogo' ? '' : st.modo, g: st.g, min: st.min, pos: st.pos, time: st.time, ver: st.ver });
    if (st.ver === 'lideres') {
      const ks = ['pts', 'reb', 'ast', 'stl', 'blk', 'fg3m', 'ts', 'fg3', 'usg', 'net', 'rapm', 'gs'], jm = maxJ * .5;
      return trocar(a, h('div.g3', ks.map(k => bloco(METS[k].r, h('ul.lista', l.filter(x => typeof x.v[k] === 'number' && (k !== 'fg3' || d.linhas.length && x.v.fg3a * (st.modo === 'total' ? 1 / maxJ : 1) >= 2)).sort((x, y) => y.v[k] - x.v[k]).slice(0, 5).map((x, i) => h('li', h('span.fraco', i + 1), foto(x.pid, x.nome), linkJ(x.pid, x.nome), h('span.fraco', eq(x.time).sigla), h('b.esp', valor(k, x.v[k])))))))), h('p.nota', `Mínimo de ${fmt(st.min, 0)} minutos no recorte. Em 3P%, ao menos 2 tentativas por jogo.`));
    }
    trocar(a, tabela({ id: 'est-' + st.g, titulo: 'Estatísticas ' + st.g, alto: '68dvh', linhas: l, ordem: [st.g === 'Tradicional' ? 'pts' : st.g === 'Eficiência' ? 'ts' : st.g === 'Impacto' ? 'net' : 'fg3', 'd'], ir: x => '#/jogador/' + x.pid, comparar: v => comparar(v, [...new Set(Object.values(GRUPOS).flat())], x => x.nome),
      colunas: [{ k: 'nome', r: 'Atleta', t: (v, x) => h('span.nome', foto(x.pid, x.nome), linkJ(x.pid, x.nome)) }, { k: 'time', r: 'Equipe', v: x => x.times.map(t => eq(t).sigla).join(', '), t: (v, x) => x.times.length > 1 ? v : linkT(x.time) }, { k: 'pos', r: 'Pos.' }, { k: 'idade', r: 'Idade', n: 1, v: x => x.idade || null }, ...(st.g === 'Tradicional' ? [] : [{ k: 'mint' }]), ...GRUPOS[st.g].map(k => ({ k }))] }), h('p.nota', INDISP));
  }; pinta();
  return h('div.pag', h('header.linha', h('h1', 'Estatísticas e líderes'), h('span.esp.fraco', `TS% da liga no recorte: ${fmt(d.tsLiga)}${d.tsLiga ? '%' : ''}`)), h('p.nota', d.descricao + '.'), h('div.linha.fim', segs({ tabela: 'Tabela', lideres: 'Líderes' }, st.ver, v => { st.ver = v; pinta(); }, 'Visualização'), segs(MODO, st.modo, async v => { try { d = await pedir('tabela', { modo: st.modo = v }); pinta(); } catch (e) { falhar(e); } }, 'Base dos números'), segs(Object.keys(GRUPOS).map(g => [g, g]), st.g, v => { st.g = v; pinta(); }, 'Grupo')),
    h('div.linha.fim', campo('Minutos mínimos', numero(st.min, v => { st.min = v || 0; pinta(); }, { min: 0 })), campo('Posição', opcoes([['', 'Todas'], ...[...new Set(d.linhas.map(l => l.pos).filter(Boolean))].sort().map(p => [p, p])], st.pos, v => { st.pos = v; pinta(); })), campo('Equipe', selTime(st.time, v => { st.time = v || ''; pinta(); }, 'Todas'))), a);
}

export async function arremessos({ q }) {
  const l = await atletas(); let pid = +q.get('j') || 0; const time = +q.get('time') || 0;
  if (!pid) pid = [...l].filter(a => !time || a.time === time).sort((a, b) => b.min - a.min)[0]?.id;
  const a = vivo(async () => { const d = await pedir('jogador/' + pid, {}); novaQuery({ j: pid, time: '' }); if (!d.participou) return vazio(`${d.nome} não atuou em ${nomeTemp(est.ctx.ano)}.`); return [h('div.linha', foto(pid, d.nome), h('h2', linkJ(pid, d.nome)), h('span.fraco', d.descricao)), moduloArremessos(pid, d.nome, d.anos)]; }); a.ir();
  const cand = l.filter(x => x.time === (time || l.find(y => y.id === pid)?.time)).sort((x, y) => y.min - x.min).slice(0, 9);
  return h('div.pag', h('h1', 'Arremessos'), h('div.linha.fim', campo('Atleta', selAtleta(x => { pid = x.id; a.ir(); }, { v: l.find(x => x.id === pid)?.nome })), h('div.linha', cand.map(x => h('button.bt.n', { onclick: () => { pid = x.id; a.ir(); } }, x.nome.split(' ').slice(1).join(' ') || x.nome)))), a);
}

export async function formacoes({ q }) {
  let time = +q.get('time') || Object.values(est.eq).sort((a, b) => a.nome.localeCompare(b.nome))[0]?.id, tam = 5, min = 50, fecha = false, A = +q.get('a') || 0, B = +q.get('b') || 0;
  const l = await atletas(), a = vivo(async () => tabFormacoes(await pedir('formacoes', { time, tam, min, fecha: fecha ? 1 : '' })));
  const dq = vivo(async () => { if (!A || !B) return h('p.nota', 'Escolha dois atletas da equipe.'); if (A === B) return h('p.aviso', 'Escolha atletas diferentes.'); novaQuery({ time, a: A, b: B }); const d = await pedir('quatro', { time, a: A, b: B }); return [tabSimples([{ k: 'caso', r: 'Situação' }, { k: 'min', r: 'Min.', n: 1, f: v => fmt(v) }, { k: 'posses', r: 'Posses', n: 1, f: v => fmt(v, 0) }, { k: 'saldo', r: 'Saldo', n: 1, f: v => sinal(v, 0) }, ...['ortg', 'drtg'].map(k => ({ k, r: rot(k), n: 1, d: METS[k].d, v: x => x[k], f: v => fmt(v) })), { k: 'net', r: 'Net', n: 1, v: x => x.net, f: v => sinal(v) }], d.casos), h('p.nota', `Soma dos ${d.jogos} jogos em que os dois estiveram à disposição da equipe na temporada. Os quatro casos cobrem todas as posses desses jogos.`)]; });
  const sel = h('div.linha.fim'), monta = () => { const el = l.filter(x => x.time === time).sort((x, y) => y.min - x.min); if (!el.some(x => x.id === A)) A = el[0]?.id; if (!el.some(x => x.id === B) || A === B) B = el.find(x => x.id !== A)?.id; const o = (v, f) => opcoes(el.map(x => [x.id, x.nome]), v, x => { f(+x); dq.ir(); }); trocar(sel, campo('Atleta A', o(A, x => { A = x; })), campo('Atleta B', o(B, x => { B = x; }))); dq.ir(); a.ir(); }; monta();
  return h('div.pag', h('h1', 'Formações'), campo('Equipe', selTime(time, v => { time = v; novaQuery({ time }); monta(); })), bloco('Juntos, separados e nenhum', sel, dq), bloco('Combinações em quadra', h('div.linha.fim', segs({ 2: 'Duplas', 3: 'Trios', 4: 'Quartetos', 5: 'Quintetos' }, 5, v => { tam = +v; a.ir(); }, 'Tamanho'), campo('Mínimo de posses', numero(min, v => { min = v || 1; a.ir(); }, { min: 1 })), segs([['', 'Todos os momentos'], [1, 'Quem fecha jogos']], '', v => { fecha = !!v; if (fecha && min > 10) { min = 10; } a.ir(); }, 'Momento')), a, h('p.nota', 'Quem fecha jogos: posses nos cinco minutos finais do quarto período e nas prorrogações, com diferença de até cinco pontos. Antes de 2015–16 os quintetos são reconstruídos pelos lances e conferidos com os minutos oficiais. A última coluna mostra a parte das posses em jogos que não fecharam.')));
}

export async function defesa({ q, sinal: s }) {
  const [t, e, l] = await Promise.all([pedir('tabela', {}, s), pedir('equipes', {}, s), atletas()]); let pid = +q.get('j') || 0; const maxJ = Math.max(1, ...t.linhas.map(x => x.v.j || 0));
  const cf = vivo(async () => { if (!pid) return h('p.nota', 'Escolha um atleta para ver contra quem ele defendeu e quem o defendeu.'); novaQuery({ j: pid }); const [d, k] = await Promise.all([pedir('confrontos', { def: pid }), pedir('confrontos', { atk: pid })]); if (d.aviso) return h('p.aviso', d.aviso);
    const cols = n => [{ k: n, r: n === 'atk' ? 'Atacante' : 'Defensor', t: (v, x) => linkJ(x.c[n], v) }, { k: 'j', r: 'Jogos', n: 1, v: x => x.c.jogos }, { k: 'p', r: 'Posses', n: 1, v: x => x.c.posses, f: v => fmt(v) }, { k: 'pts', r: 'PTS', n: 1, v: x => x.c.pts, f: v => fmt(v, 0) }, { k: 'fg', r: 'Quadra', v: x => `${x.c.fgm}/${x.c.fga}` }, { k: 'fgp', r: 'FG%', n: 1, v: x => x.c.fga ? x.c.fgm / x.c.fga * 100 : null, f: v => fmt(v) }, { k: '3', r: '3 pts', v: x => `${x.c.fg3m}/${x.c.fg3a}` }, { k: 'tov', r: 'ERR', n: 1, v: x => x.c.tov }, { k: 'blk', r: 'TOC', n: 1, v: x => x.c.blk }];
    return h('div.g2.larga', h('div', h('h3', 'Quem ele defendeu'), tabela({ id: 'conf-def', alto: '380px', linhas: d.linhas, colunas: cols('atk') })), h('div', h('h3', 'Quem o defendeu'), tabela({ id: 'conf-atk', alto: '380px', linhas: k.linhas, colunas: cols('def') }))); }); cf.ir();
  return h('div.pag', h('h1', 'Defesa'), h('div.g2.larga', bloco('Defesa das equipes', tabela({ id: 'def-eq', alto: '460px', linhas: e.filter(x => x.v.j), ordem: ['drtg', 'a'], colunas: [{ k: 'nome', r: 'Equipe', t: (v, x) => linkT(x.time) }, ...['drtg', 'oefg', 'otovp', 'drbp', 'oftr', 'stl', 'blk'].map(k => ({ k }))] })), bloco('Defesa individual e impacto coletivo', tabela({ id: 'def-ind', alto: '460px', linhas: t.linhas.filter(x => x.v.mint >= maxJ * 12), ordem: ['drapm', 'd'], colunas: [{ k: 'nome', r: 'Atleta', t: (v, x) => linkJ(x.pid, v) }, { k: 'time', r: 'Eq.', v: x => eq(x.time).sigla }, ...['stlp', 'blkp', 'drbp', 'pf', 'drtg', 'drapm', 'dbpm'].map(k => ({ k }))] }), h('p.nota', 'ROU%, TOC%, RD% e faltas são do atleta. DRtg é da equipe com ele em quadra. O RAPM def. tenta separar os dois.'))),
    bloco('Confrontos defensivos', campo('Atleta', selAtleta(x => { pid = x.id; cf.ir(); }, { v: l.find(x => x.id === pid)?.nome })), cf, h('p.nota', 'Publicados pela NBA desde 2017–18, por posses parciais. Defesa por ajuda e trocas fazem o par marcado variar.')), h('p.nota', INDISP));
}
