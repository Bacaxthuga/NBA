import { h, maq, api, pedir, est, eq, foto, logo, linkJ, linkT, fmt, sinal, dataBR, hora, quando, relogio, nomeTemp, bloco, vazio, tabela, tabSimples, nums, segs, opcoes, campo, guias, vivo, trocar, FASES, notas, h as el } from './nucleo.js';
import { quadro, cor } from './graf.js';
import { quadra, legendaQuadra, MODOS } from './quadra.js';
import { abs, fimDe, perDe, relDe, dentro, boxDe, placarEm, trechosEm } from './intervalo.js';
import { lances as tabLances } from './arremessos.js';
import { novaQuery } from './app.js';
import { faltaTemporada } from './coleta.js';

const nomePer = p => p > 4 ? (p > 5 ? p - 4 + 'ª prorrogação' : 'Prorrogação') : p + 'º quarto';
const mm = v => { const m = /^\s*(\d{1,2}):([0-5]\d)\s*$/.exec(v); return m ? +m[1] * 60 + +m[2] : null; };

export async function jogo({ id, q, sinal: s, titulo }) {
  const n0 = +String(id).slice(3, 5), aj = n0 > 90 ? 1900 + n0 : 2000 + n0, tj = est.info.temporadas.find(t => t.ano === aj);
  if (tj && !tj.instalada) return faltaTemporada(tj, `Jogo de ${tj.nome}`, h('p.nota', `Os detalhes deste jogo vêm com a temporada ${tj.nome}, que não está neste ${maq()}.`));
  const d = await pedir('jogo/' + id, aj !== est.ctx.ano ? { ano: aj, corte: '' } : {}, s), j = d.jogo, C = eq(j.casa), F = eq(j.fora), c = cor(), n = 4 + j.pror, FIM = fimDe(n);
  titulo(`${F.sigla} ${j.pf} × ${j.pc} ${C.sigla}`);
  const nome = new Map(d.box.map(b => [b.pid, b.nome])); let I = null; const inicial = (q.get('i') || '').split('-').map(Number); if (inicial.length === 2 && inicial[1] > inicial[0]) I = inicial;
  const sg = t => t === j.casa ? C.sigla : F.sigla, pin = [];
  const cf = c.cat[1], cc = c.cat[0];
  const area = h('div.pag'), fx = h('div.bloco.fixo', { style: 'top:-20px;padding:10px 14px' });
  const muda = i => { I = i && (i[0] <= 0 && i[1] >= FIM) ? null : i; novaQuery({ i: I ? I.map(Math.round).join('-') : '' }); barra(); pinta(); };
  function barra() {
    const p = I ? perDe(I[0]) : '', ini = h('input', { value: I ? relogio(relDe(I[0])) : '12:00', style: 'width:72px', 'aria-label': 'De', placeholder: '8:00' }), mesmo = I && perDe(I[1] - 1) === p, fim = h('input', { value: I ? relogio(relDe(I[1], perDe(I[1] - .01))) : '0:00', style: 'width:72px', 'aria-label': 'Até', placeholder: '3:00' });
    const sel = opcoes([['', 'Jogo inteiro'], ...Array.from({ length: n }, (_, i) => [i + 1, nomePer(i + 1)])], p, v => muda(v ? [v <= 4 ? (v - 1) * 720 : 2880 + (v - 5) * 300, fimDe(+v)] : null));
    const ap = () => { const P = +sel.value || 1, a = mm(ini.value), b = mm(fim.value), T = P > 4 ? 300 : 720; if (a === null || b === null || a > T || b > a) { trocar(er, 'Use o relógio do período, do maior para o menor, como 8:00 até 3:00.'); return; } muda([abs(P, a), abs(P, b)]); }; const er = h('span.ruim');
    for (const x of [ini, fim]) x.addEventListener('keydown', e => e.key === 'Enter' && ap());
    const [pc, pf] = placarEm(d, I || [0, FIM]);
    trocar(fx, h('div.linha.fim', campo('Período', sel), campo('Do relógio', ini), campo('Até', fim), h('button.bt.p', { onclick: ap }, 'Aplicar intervalo'), I && h('button.bt', { onclick: () => muda(null) }, 'Jogo inteiro'), er, h('span.esp', { style: 'text-align:right' }, I ? [h('b', `${F.sigla} ${pf} × ${pc} ${C.sigla}`), h('br'), h('span.fraco', `no intervalo${mesmo ? '' : ', em mais de um período'}`)] : h('span.fraco', 'O intervalo filtra todas as visualizações abaixo.'))));
  }
  const xt = Array.from({ length: n + 1 }, (_, i) => ({ v: i === 0 ? 0 : fimDe(i), r: i === 0 ? 'Início' : i > 4 ? 'P' + (i - 4) : i + 'º Q' }));
  const lin = (tit, series, extra) => quadro({ tipo: 'linhas', alt: 270, titulo: tit, series, xt, x: [0, FIM], marcas: false, degrau: true, rotFim: false, fdx: v => `${nomePer(perDe(Math.min(v, FIM - 1)))}, ${relogio(relDe(v, perDe(Math.min(v, FIM - 1))))}`, sel: I, aoSelecionar: (a, b) => muda([a, b]), ...extra });
  let modoQ = 'pontos', timeQ = 0;
  function pinta() {
    const i = I || [0, FIM], P = d.placar, ar = d.arremessos.filter(a => dentro(a, I)), la = d.lances.filter(l => dentro(l, I)), tr = trechosEm(d, I);
    const box = I ? boxDe(d, I) : d.box.filter(b => b.seg).map(b => ({ ...b, reb: b.orb + b.drb }));
    const tb = t => tabela({ id: 'box', linhas: box.filter(b => b.time === t), ordem: ['seg', 'd'], colunas: [{ k: 'nome', r: 'Atleta', t: (v, l) => h('span', linkJ(l.pid, v), l.titular && h('span.fraco', { title: 'Titular' }, ' T')) }, { k: 'seg', r: 'Min.', n: 1, f: v => relogio(v) }, { k: 'pts', r: 'PTS', n: 1 }, { k: 'reb', r: 'REB', n: 1 }, { k: 'ast', r: 'AST', n: 1 }, { k: 'stl', r: 'ROU', n: 1 }, { k: 'blk', r: 'TOC', n: 1 }, { k: 'tov', r: 'ERR', n: 1, inv: 1 }, { k: 'arq', r: 'Quadra', v: l => `${l.fgm}/${l.fga}` }, { k: 'ar3', r: '3 pts', v: l => `${l.fg3m}/${l.fg3a}` }, { k: 'ft', r: 'LL', v: l => `${l.ftm}/${l.fta}` }, { k: 'pf', r: 'FAL', n: 1, inv: 1 }, !I && { k: 'pm', r: '+/−', n: 1, f: v => sinal(v, 0) }].filter(Boolean) });
    const mapa = h('div'), pm = () => { const v = t => { const x = ar.filter(a => a.time === t), cv = x.filter(a => a.made).length; return h('div', h('h3', h('span.nome', logo(t), `${eq(t).nome}: ${cv} de ${x.length} (${x.length ? fmt(cv / x.length * 100) + '%' : '–'})`)), quadra({ pontos: x, zonas: [], modo: modoQ })); }; trocar(mapa, h('div.linha', segs({ pontos: 'Pontos', volume: 'Volume', ppt: 'Pontos por tentativa' }, modoQ, m => { modoQ = m; pm(); }, 'Mapa'), legendaQuadra(modoQ)), h('div.g2', v(j.fora), v(j.casa))); }; pm();
    const cs = d.corridas.filter(x => !I || (x.fim >= I[0] && x.ini <= I[1])), quint = {};
    for (const t of tr) for (const [k, time] of [['casa', j.casa], ['fora', j.fora]]) { const id = [...t[k]].sort().join('-'), o = quint[id] ||= { time, pids: t[k], seg: 0, pro: 0, con: 0, ok: true }; o.seg += t.b - t.a; o.pro += k === 'casa' ? t.pc : t.pf; o.con += k === 'casa' ? t.pf : t.pc; o.ok &&= t.certo; }
    const sub = la.filter(l => l.tipo === 'substitution'), dec = d.decisivos.filter(l => dentro(l, I));
    trocar(area,
      h('div.g2', bloco('Evolução do placar', h('div.leg', h('span', h('i', { style: 'background:' + cf }), F.sigla), h('span', h('i', { style: 'background:' + cc }), C.sigla), h('span', 'Arraste no gráfico para escolher um intervalo.')), lin('Evolução do placar', [{ r: F.sigla, cor: cf, p: P.map(p => ({ x: p.s, y: p.pf })) }, { r: C.sigla, cor: cc, p: P.map(p => ({ x: p.s, y: p.pc })) }], { fv: v => fmt(v, 0) })),
        bloco(`Probabilidade estimada de vitória: ${C.sigla}`, lin('Probabilidade de vitória do mandante', [{ r: C.sigla, cor: cc, p: P.map(p => ({ x: p.s, y: p.wp })) }], { y: [0, 100], ref: 50, fv: v => fmt(v, 0) + '%', fy: v => fmt(v, 0) + '%' }), h('details', h('summary', 'Método'), h('p.nota', d.metodoWP)))),
      nums([['Viradas', d.viradas, 'jogo inteiro'], ['Empates', d.empates, 'jogo inteiro'], [`Maior vantagem ${F.sigla}`, d.maiorFora], [`Maior vantagem ${C.sigla}`, d.maiorCasa], ['Lances no trecho', fmt(la.length, 0)], ['Arremessos no trecho', ar.length]]),
      I && h('p.nota', 'Box score do intervalo refeito pelos lances. Assistências são lidas da descrição do lance. O +/− só aparece no jogo inteiro.'),
      h('div.g2', bloco(F.nome, tb(j.fora)), bloco(C.nome, tb(j.casa))), bloco('Mapa de arremessos', mapa),
      h('div.g2', bloco('Corridas de pontos', cs.length ? h('ul.lista', cs.map(x => h('li', logo(x.time), h('b', `${x.pts}–0`), `${nomePer(perDe(x.ini))} ${relogio(relDe(x.ini))} a ${perDe(x.fim - 1) !== perDe(x.ini) ? nomePer(perDe(x.fim - 1)) + ' ' : ''}${relogio(relDe(x.fim, perDe(x.fim - .01)))}`, h('button.bt.n.esp', { onclick: () => muda([x.ini, x.fim]) }, 'Filtrar')))) : h('p.nota', 'Nenhuma corrida de 8 ou mais pontos sem resposta no trecho.')), bloco('Lances decisivos', dec.length ? h('ul.lista', dec.map(l => h('li', h('span.fraco', { style: 'white-space:nowrap' }, `${nomePer(l.per)} ${relogio(l.rel)}`), h('span', l.desc), h('span.esp', { 'data-dica': 'Mudança na chance de vitória do mandante, em pontos percentuais.', tabindex: 0 }, sinal(l.dif))))) : h('p.nota', 'Nenhum dos lances mais decisivos do jogo está no trecho.'))),
      bloco('Quintetos no trecho', tabela({ id: 'quint', alto: '420px', linhas: Object.values(quint), ordem: ['seg', 'd'], colunas: [{ k: 'time', r: 'Eq.', v: l => sg(l.time) }, { k: 'n', r: 'Quinteto', larg: 1, v: l => l.pids.map(p => nome.get(p) || p).join(', ') }, { k: 'seg', r: 'Min.', n: 1, f: relogio }, { k: 'pl', r: 'Placar', v: l => `${l.pro}–${l.con}` }, { k: 'sd', r: 'Saldo', n: 1, v: l => l.pro - l.con, f: v => sinal(v, 0) }, { k: 'ok', r: 'Formação', v: l => l.ok ? 'Confirmada' : 'Estimada' }] })),
      !I && bloco('Minutos por quarto', h('p.nota', 'Contados por posse de bola: podem diferir alguns segundos do box score.'), tabela({ id: 'min-q', alto: '380px', linhas: Object.entries(d.minPorQuarto).map(([p, v]) => ({ pid: +p, nome: nome.get(+p) || p, time: d.box.find(b => b.pid === +p)?.time, v })), ordem: ['tot', 'd'], colunas: [{ k: 'nome', r: 'Atleta' }, { k: 'time', r: 'Eq.', v: l => sg(l.time) }, ...Array.from({ length: n }, (_, k) => ({ k: 'q' + k, r: k > 3 ? 'P' + (k - 3) : k + 1 + 'ºQ', n: 1, v: l => l.v[k] || 0, f: v => fmt(v) })), { k: 'tot', r: 'Total', n: 1, v: l => l.v.reduce((a, b) => a + b, 0), f: v => fmt(v) }] })),
      bloco(`Substituições (${sub.length})`, h('details', h('summary', 'Mostrar trocas'), h('ul.lista', sub.map(l => h('li', h('span.fraco', `${nomePer(l.per)} ${relogio(l.rel)}`), logo(l.time), l.desc.replace('SUB: ', 'Entra ').replace(' FOR ', ', sai ')))))),
      bloco('Lance a lance', tabela({ id: 'pbp', alto: '520px', lim: 120, linhas: la, colunas: [{ k: 'per', r: 'Período', n: 1 }, { k: 'rel', r: 'Relógio', n: 1, f: relogio }, { k: 'time', r: 'Eq.', v: l => l.time ? sg(l.time) : '' }, { k: 'desc', r: 'Lance (texto original da NBA)', larg: 1 }, { k: 'pl', r: 'Placar', v: l => `${l.pf} × ${l.pc}` }] })));
  }
  barra(); pinta();
  const lz = (id, p, v) => h('div', { style: 'display:grid;justify-items:center;gap:4px' }, logo(id, 'g', eq(id).nome), linkT2(id), h('strong', { style: 'font-size:2.6rem;line-height:1;font-stretch:85%' }, p), v && h('span.tag.v', 'Vencedor'));
  return h('div.pag', h('h1.oculto', `${F.nome} ${j.pf}, ${C.nome} ${j.pc}`), h('header.cab.placar', lz(j.fora, j.pf, j.pf > j.pc), h('div', { style: 'text-align:center' }, h('div', dataBR(j.data)), h('div.fraco', FASES[j.fase] + (j.pror ? `, ${j.pror} prorrogação` + (j.pror > 1 ? 'ões' : '') : '')), h('table', { style: 'width:auto;margin:6px auto 0' }, h('tbody', [[F.sigla, 1], [C.sigla, 0]].map(([t, k]) => h('tr', h('td', t), d.periodos.map(p => h('td.num', p[k]))))))), lz(j.casa, j.pc, j.pc > j.pf)),
    d.incompleto && h('p.aviso', 'O lance a lance deste jogo está incompleto na fonte. Formações, corridas e probabilidade podem ter lacunas.'), h('p.nota', `Leitura da base em ${quando(est.info.temporadas.find(t => t.ano === est.ctx.ano)?.geradoEm)}.`), fx, area, h('a.bt', { href: '#/relatorios?t=posjogo&jogo=' + j.id, style: 'justify-self:start' }, 'Gerar relatório pós-jogo'), await notas('jogo/' + id, `${F.sigla} em ${C.sigla}, ${dataBR(j.data)}`));
}
const linkT2 = id => h('a', { href: '#/equipe/' + id }, eq(id).nome);

export async function aovivo({ id, sinal: s }) {
  if (est.ctx.corte) return h('div.pag', h('h1', 'Ao vivo'), h('p.aviso', 'O placar ao vivo fica oculto enquanto houver data de corte.'));
  if (id) return detalhe(id, s);
  const a = vivo(async () => { const r = await api('aovivo'); const l = r.dia?.jogos || []; return [r.erro && h('div.aviso.erro', h('p', r.erro), h('p', r.dia ? `Mostrando a última leitura, de ${quando(r.dia.lido)}.` : 'Ainda não há leitura válida nesta sessão.')), r.dia && !r.erro && h('p.nota', `Jogos de ${dataBR(r.dia.data)}. Última leitura: ${quando(r.dia.lido)}. Fonte: ${r.dia.fonte || "NBA LiveData"}${r.dia.aviso ? ', porque ' + r.dia.aviso : ''}.`), l.length ? h('div.jogos', l.map(j => h('a.jg', { href: '#/aovivo/' + j.id }, h('span.t', logo(j.fora), j.siglaFora), h('b', j.status > 1 ? j.pf : ''), h('span.t', logo(j.casa), j.siglaCasa), h('b', j.status > 1 ? j.pc : ''), h('small', j.status === 1 ? 'Começa às ' + hora(j.inicio) : j.texto)))) : !r.erro && vazio('Nenhum jogo no dia.')]; });
  a.ir(); repetir(s, () => a.ir(), 20000);
  return h('div.pag', h('header.linha', h('h1', 'Ao vivo'), h('button.bt.esp', { onclick: () => a.ir() }, 'Atualizar agora')), a, h('p.nota', 'Leituras automáticas a cada 20 segundos enquanto esta página estiver aberta. Horários de Brasília.'));
}
const repetir = (s, f, ms) => { const t = setInterval(() => document.hidden || f(), ms); s.addEventListener('abort', () => clearInterval(t)); };
async function detalhe(id, s) {
  let per = 0; const a = vivo(async () => {
    const d = await api('aovivo/' + id), t = x => tabela({ id: 'vivo', linhas: d.box.filter(b => b.time === x && (b.seg || b.quadra)), ordem: ['pts', 'd'], colunas: [{ k: 'nome', r: 'Atleta', t: (v, l) => h('span', l.pid ? linkJ(l.pid, v) : v, l.quadra && h('span.tag.v', { style: 'margin-left:6px' }, 'Em quadra')) }, { k: 'seg', r: 'Min.', n: 1, f: relogio }, ...[['pts', 'PTS'], ['reb', 'REB'], ['ast', 'AST'], ['stl', 'ROU'], ['blk', 'TOC'], ['tov', 'ERR']].map(([k, r]) => ({ k, r, n: 1 })), { k: 'arq', r: 'Quadra', v: l => `${l.fgm}/${l.fga}` }, { k: 'ar3', r: '3 pts', v: l => `${l.fg3m}/${l.fg3a}` }] });
    return [d.erro && h('p.aviso', d.erro), h('div.cab', { style: 'justify-content:center' }, logo(d.fora, 'g'), h('h2', { style: 'font-size:2rem' }, `${d.pf} × ${d.pc}`), logo(d.casa, 'g')), h('p.nota', { style: 'margin:auto' }, `${d.texto}. Última leitura: ${quando(d.lido)}. Fonte: ${d.fonte}.`), h('div.g2', bloco(d.siglaFora, t(d.fora)), bloco(d.siglaCasa, t(d.casa))), bloco('Lances', tabela({ id: 'pbp-vivo', alto: '460px', linhas: [...d.lances].reverse(), colunas: [{ k: 'per', r: 'Período', n: 1 }, { k: 'rel', r: 'Relógio', n: 1, f: relogio }, { k: 'desc', r: 'Lance (texto original)', larg: 1 }, { k: 'pl', r: 'Placar', v: l => `${l.pf} × ${l.pc}` }] }))];
  }); a.ir(); repetir(s, () => a.ir(), 15000);
  return h('div.pag', h('header.linha', h('h1', 'Jogo ao vivo'), h('a.bt.esp', { href: '#/aovivo' }, 'Todos os jogos'), h('button.bt', { onclick: () => a.ir() }, 'Atualizar agora')), a);
}
