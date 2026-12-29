// Tipos de jogada, rastreamento, esforço defensivo e movimentações publicadas.
import { h, pedir, est, eq, foto, linkJ, linkT, fmt, pc, sinal, dataBR, nomeTemp, bloco, vazio, tabela, tabSimples, nums, segs, opcoes, campo, numero, guias, vivo, comparar, selTime, FASES } from './nucleo.js';
import { novaQuery } from './app.js';

const div = (a, b, m = 1) => b > 0 ? a / b * m : null;
const N = (k, r, v, c = 1, d) => ({ k: 'x_' + k, r, n: 1, v, f: typeof c === 'function' ? c : x => fmt(x, c), d });
const quem = [{ k: 'nome', r: 'Atleta', t: (v, l) => h('span.nome', foto(l.pid, l.nome), linkJ(l.pid, l.nome)) }, { k: 'time', r: 'Equipe', v: l => eq(l.time).sigla, t: (v, l) => linkT(l.time) }];
const J = [N('j', 'Jogos', l => l.jogos, 0), N('min', 'Min. por jogo', l => div(l.min, l.jogos))];
const pj = (k, r, d, c = 1) => N(k, r, l => div(l[k], l.jogos), c, (d || r) + ', por jogo.');

/* Cada grupo do rastreamento: colunas, ordem inicial e volume mínimo por jogo */
export const RASTREIO = {
  inf: { r: 'Infiltrações', o: 'inf', m: l => l.inf, c: [pj('inf', 'Infiltrações', 'Ataques à cesta com drible a partir de fora do garrafão'), pj('infpts', 'Pontos'), N('infppi', 'Pontos por infiltração', l => div(l.infpts, l.inf), 2), N('inffg', 'FG%', l => div(l.inffgm, l.inffga, 100), pc), N('infa', 'Assistência %', l => div(l.infast, l.inf, 100), pc, 'Parte das infiltrações que termina em assistência.'), N('infe', 'Erro %', l => div(l.inftov, l.inf, 100), pc)] },
  rec: { r: 'Recebe e arremessa', o: 'recfga', m: l => l.recfga, c: [pj('recfga', 'Tentativas', 'Arremessos sem drible, com a bola por menos de dois segundos, a pelo menos 10 pés'), pj('recpts', 'Pontos'), N('recfg', 'FG%', l => div(l.recfgm, l.recfga, 100), pc), pj('rec3a', '3PA'), N('rec3', '3P%', l => div(l.rec3m, l.rec3a, 100), pc), N('recefg', 'eFG%', l => div(l.recfgm + .5 * l.rec3m, l.recfga, 100), pc)] },
  dri: { r: 'Após drible', o: 'drifga', m: l => l.drifga, c: [pj('drifga', 'Tentativas', 'Arremessos após um ou mais dribles, a pelo menos 10 pés'), pj('dripts', 'Pontos'), N('drifg', 'FG%', l => div(l.drifgm, l.drifga, 100), pc), pj('dri3a', '3PA'), N('dri3', '3P%', l => div(l.dri3m, l.dri3a, 100), pc), N('driefg', 'eFG%', l => div(l.drifgm + .5 * l.dri3m, l.drifga, 100), pc)] },
  pas: { r: 'Passes', o: 'astpot', m: l => l.passes, c: [pj('passes', 'Passes feitos'), pj('receb', 'Passes recebidos'), pj('astpot', 'Assistências potenciais', 'Passes que levam a arremesso, certo ou errado'), pj('ast2', 'Segunda assistência', 'Passe para quem deu a assistência'), pj('astpts', 'Pontos criados', 'Pontos marcados após assistências dele')] },
  toq: { r: 'Toques', o: 'toques', m: l => l.toques, c: [pj('toques', 'Toques'), N('bola', 'Minutos com a bola', l => div(l.bola, l.jogos), 1, 'Tempo com a posse, em minutos por jogo.'), N('segtq', 'Segundos por toque', l => l.segtq, 2), N('dribtq', 'Dribles por toque', l => l.dribtq, 2), pj('poste', 'No poste baixo'), pj('garraf', 'No garrafão')] },
  aro: { r: 'Defesa do aro', o: 'aro', m: l => l.arofga, c: [pj('arofga', 'Arremessos defendidos', 'Tentativas a menos de 6 pés com ele como defensor próximo'), N('aro', 'FG% sofrido', l => div(l.arofgm, l.arofga, 100), pc, 'Quanto menor, melhor.')], asc: true },
  reb: { r: 'Rebotes', o: 'rebch', m: l => l.rebch, c: [pj('reb', 'Rebotes'), pj('rebch', 'Chances', 'Rebotes em que ele esteve a até 3,5 pés da bola'), N('rebp', 'Aproveitamento', l => div(l.reb, l.rebch, 100), pc, 'Rebotes sobre chances.'), N('rebd', 'Disputados', l => div(l.rebdisp, l.reb, 100), pc, 'Parte dos rebotes com um adversário a até 3,5 pés.')] },
  vel: { r: 'Velocidade e distância', o: 'km', m: l => l.min, c: [N('km', 'Km por jogo', l => div(l.km, l.jogos), 2), N('km36', 'Km por 36 min', l => div(l.km, l.min, 36), 2), N('vel', 'Velocidade média (km/h)', l => l.vel, 2)] },
};
export const JOG = [N('posses', 'Posses', l => l.posses, 0), N('freq', 'Frequência', l => l.freq, pc, 'Parte das posses do atleta que termina neste tipo de jogada.'), N('ppp', 'Pontos por posse', l => div(l.pts, l.posses), 2), N('efg', 'eFG%', l => l.efg, pc), N('erro', 'Erro %', l => l.erro, pc), N('pct', 'Percentil', l => l.percentil, 0, 'Percentil publicado pela fonte entre os atletas da liga. Na defesa, mais alto também é melhor.')];
const p36 = (k, r, d) => N(k, r, l => div(l[k], l.min, 36), 1, d + ', por 36 minutos.');
export const ESF = [p36('cont', 'Contestados', 'Arremessos contestados'), p36('cont3', 'Contestados de 3', 'Arremessos de três contestados'), p36('desvio', 'Desvios', 'Passes ou bolas desviadas na defesa'), p36('soltas', 'Bolas soltas', 'Bolas soltas recuperadas'), p36('bloq', 'Bloqueios de rebote', 'Bloqueios de rebote (box outs)'), p36('tela', 'Assistências de tela', 'Telas que geram cesta direta'), N('carga', 'Cargas provocadas', l => l.carga, 0, 'Faltas ofensivas provocadas, no total do recorte.')];
const fonte = 'Dados da NBA Stats publicados pelo sportsdataverse-data.';
const aviso = d => d.aviso && h('p.aviso', d.aviso);

const nota = x => x.pt ? h('span', { title: 'Texto original: ' + x.texto }, x.pt) : h('span', { lang: 'en' }, x.texto);
export const listaTrans = l => h('div', h('h3', 'Notas de movimentação (ESPN)'), h('ul.lista', l.map(x => h('li', h('span', linkT(x.time)), h('div', h('span.tag', x.tipo), ' ', nota(x))))));
export const tabTrans = (l, semEq) => tabela({ id: 'trans', titulo: 'Movimentações', alto: '66dvh', linhas: l, colunas: [{ k: 'data', r: 'Data', f: dataBR }, ...(semEq ? [] : [{ k: 'time', r: 'Equipe', v: x => eq(x.time).sigla, t: (v, x) => linkT(x.time) }]), { k: 'tipo', r: 'Tipo' }, { k: 'texto', r: 'Nota', larg: 1, v: x => x.pt || x.texto, t: (v, x) => nota(x) }] });

export async function jogadas({ q }) {
  const s = { aba: q.get('v') || 'tipos', lado: q.get('lado') || 'A', tipo: q.get('tipo') || 'Isolamento', g: q.get('g') || 'inf', time: +q.get('time') || 0, min: null, cat: '' };
  const grava = () => novaQuery({ v: s.aba === 'tipos' ? '' : s.aba, lado: s.lado === 'A' ? '' : s.lado, tipo: s.aba === 'tipos' ? s.tipo : '', g: s.aba === 'rastreio' ? s.g : '', time: s.time || '' });
  const doTime = l => !s.time || l.time === s.time, eqs = f => campo('Equipe', selTime(s.time, v => { s.time = v; f(); }, 'Todas'));
  const cmp = cols => v => comparar(v.map(l => ({ nome: l.nome, l })), cols, x => x.nome);
  const telas = {
    async tipos() {
      const d = await pedir('avancado', { tabela: 'jogadas' }); if (d.aviso) return aviso(d);
      const c = vivo(async () => {
        grava(); const ts = [...new Set(d.linhas.filter(l => l.lado === s.lado).map(l => l.tipo))]; if (!ts.includes(s.tipo)) s.tipo = ts[0];
        const t = d.linhas.filter(l => l.lado === s.lado && l.tipo === s.tipo), mx = Math.max(...t.map(l => l.posses)), min = s.min ?? Math.round(mx * .15);
        return [h('div.linha.fim', segs({ A: 'Ataque', D: 'Defesa' }, s.lado, v => { s.lado = v; s.min = null; c.ir(); }, 'Lado'), campo('Tipo de jogada', opcoes(ts, s.tipo, v => { s.tipo = v; s.min = null; c.ir(); })), eqs(() => c.ir()), campo('Posses mínimas', numero(min, v => { s.min = v || 0; c.ir(); }, { min: 0 }))),
          tabela({ id: 'jogadas', titulo: s.tipo, alto: '62dvh', linhas: t.filter(l => l.posses >= min && doTime(l)), ordem: ['x_ppp', s.lado === 'A' ? 'd' : 'a'], ir: l => '#/jogador/' + l.pid + '?aba=jogadas', colunas: [...quem, J[0], ...JOG] }),
          h('p.nota', `${FASES[est.ctx.fase]} inteira de ${nomeTemp(est.ctx.ano)}. A classificação é da Synergy, publicada pela NBA. Atletas trocados têm uma linha por equipe.${s.lado === 'D' ? ' Na defesa, menos pontos por posse é melhor.' : ''}`)];
      }); c.ir(); return c;
    },
    async rastreio() {
      const d = await pedir('avancado', { tabela: 'rastreio' }); if (d.aviso) return aviso(d);
      const c = vivo(async () => {
        grava(); const G = RASTREIO[s.g] || RASTREIO.inf, jm = Math.max(...d.linhas.map(l => l.jogos)), mj = s.min ?? Math.round(jm * .3), piso = [...d.linhas].map(l => div(G.m(l), l.jogos) || 0).sort((a, b) => b - a)[Math.min(249, d.linhas.length - 1)] * (s.min === null ? 1 : 0);
        return [h('div.linha.fim', campo('Indicador', opcoes(Object.entries(RASTREIO).map(([k, x]) => [k, x.r]), s.g, v => { s.g = v; c.ir(); })), eqs(() => c.ir()), campo('Jogos mínimos', numero(mj, v => { s.min = v || 0; c.ir(); }, { min: 0 }))),
          tabela({ id: 'rastreio-' + s.g, titulo: G.r, alto: '62dvh', linhas: d.linhas.filter(l => l.jogos >= mj && (div(G.m(l), l.jogos) || 0) >= piso && doTime(l)), ordem: ['x_' + G.o, G.asc ? 'a' : 'd'], ir: l => '#/jogador/' + l.pid + '?aba=jogadas', colunas: [...quem, ...J, ...G.c] }),
          h('p.nota', `Totais da fase inteira medidos pelo rastreamento óptico da NBA. ${s.min === null ? 'Entram os 250 atletas com mais volume neste indicador; mude os jogos mínimos para ver todos.' : ''} Atletas trocados aparecem com a última equipe.`)];
      }); c.ir(); return c;
    },
    async esforco() {
      const d = await pedir('avancado', { tabela: 'esforco' }); if (d.aviso) return aviso(d); if (!d.linhas.length) return vazio('Sem jogos neste recorte.');
      const c = vivo(async () => {
        grava(); const mx = Math.max(...d.linhas.map(l => l.min)), min = s.min ?? Math.round(mx * .25);
        return [h('div.linha.fim', eqs(() => c.ir()), campo('Minutos mínimos', numero(min, v => { s.min = v || 0; c.ir(); }, { min: 0 }))), tabela({ id: 'esforco', titulo: 'Esforço', alto: '62dvh', linhas: d.linhas.filter(l => l.min >= min && doTime(l)), ordem: ['x_desvio', 'd'], ir: l => '#/jogador/' + l.pid + '?aba=jogadas', colunas: [...quem, ...J, ...ESF] }),
          h('p.nota', 'Vem jogo a jogo, então respeita fase, período e data de corte.')];
      }); c.ir(); return c;
    },
    async mov() {
      const c = vivo(async () => {
        grava(); const d = await pedir('avancado', { tabela: 'transacoes', time: s.time || '' }); if (d.aviso) return aviso(d); const ts = [...new Set(d.linhas.map(l => l.tipo))].sort();
        return [h('div.linha.fim', eqs(() => c.ir()), campo('Tipo', opcoes([['', 'Todos'], ...ts.map(t => [t, t])], s.cat, v => { s.cat = v; c.ir(); }))), tabTrans(d.linhas.filter(l => !s.cat || l.tipo === s.cat)), h('p.nota', 'Notas publicadas pela ESPN, de julho a junho da temporada escolhida e nunca depois da data de corte. A cobertura começa em janeiro de 2026. A tradução segue regras fixas; o texto original aparece ao passar o mouse, e as notas sem tradução segura ficam em inglês.')];
      }); c.ir(); return c;
    },
  };
  const area = vivo(k => { s.min = null; s.aba = k; return telas[k](); });
  return h('div.pag', h('header', h('h1', 'Jogadas e rastreamento'), h('p.nota', fonte)), guias([['tipos', 'Tipos de jogada'], ['rastreio', 'Rastreamento'], ['esforco', 'Esforço'], ['mov', 'Movimentações']], telas[s.aba] ? s.aba : 'tipos', k => area.ir(k)), area);
}

/* Aba do atleta */
export async function abaJogador(pid) {
  const [j, r, e, t] = await Promise.all(['jogadas', 'rastreio', 'esforco', 'transacoes'].map(x => pedir('avancado', { tabela: x, pid })));
  const lado = l => j.linhas.filter(x => x.lado === l), tj = l => tabSimples([...(new Set(l.map(x => x.time)).size > 1 ? [quem[1]] : []), { k: 'tipo', r: 'Tipo de jogada' }, ...JOG], l.sort((a, b) => b.posses - a.posses));
  const x = r.linhas[0], el = e.linhas[0], val = c => [c.r, c.f(c.v(x))];
  return [bloco('Tipos de jogada', aviso(j) || (j.linhas.length ? h('div', h('div', h('h3', 'No ataque'), lado('A').length ? tj(lado('A')) : h('p.nota', 'Sem posses suficientes.')), h('div', h('h3', 'Defendendo'), lado('D').length ? tj(lado('D')) : h('p.nota', 'Sem posses suficientes.'))) : vazio('Sem registro nesta fase.'))),
    bloco('Rastreamento', aviso(r) || (x ? h('div.g3', Object.values(RASTREIO).map(G => h('div', h('h3', G.r), h('table', h('tbody', G.c.map(c => { const [a, b] = val(c); return h('tr', h('td', c.d ? { 'data-dica': c.d, tabindex: 0 } : {}, a), h('td.num', b)); })))))) : vazio('Sem registro nesta fase.'))),
    bloco('Esforço', aviso(e) || (el ? [nums(ESF.map(c => [c.r, c.f(c.v(el)), c.k === 'x_carga' ? 'no total' : 'por 36 min'])), h('p.nota', `${el.jogos} jogos e ${fmt(el.min, 0)} minutos no recorte.`)] : vazio('Sem jogos no recorte.'))),
    t.linhas.length ? bloco('Movimentações', tabTrans(t.linhas)) : null, h('p.nota', fonte)];
}
