import { h, clique, api, pedir, est, eq, qs, logo, foto, linkJ, linkT, fmt, sinal, valor, rot, dica, dataBR, hora, nomeTemp, bloco, vazio, tabela, tabSimples, nums, segs, opcoes, campo, guias, vivo, botaoFav, notas, comparar, trocar, selTime, times, FASES, falhar } from './nucleo.js';
import { quadro, cor } from './graf.js';
import { cartaoJogo, lidosAoVivo } from './pg_inicio.js';
import { tabFormacoes, MODO, datas } from './pg_jogador.js';
import { novaQuery, contexto } from './app.js';

const EQ = ['v', 'd', 'vit', 'pts', 'ptsc', 'saldo', 'ortg', 'drtg', 'net', 'pace', 'efg', 'tovp', 'orbp', 'ftr', 'oefg', 'otovp', 'drbp', 'oftr', 'ts', 'fg', 'fg3', 'ft', 'tpar', 'reb', 'ast', 'stl', 'blk', 'tov'];
const net = v => h('span', { class: v > 0 ? 'bom' : v < 0 ? 'ruim' : '' }, sinal(v));

export async function equipes({ sinal: s }) {
  const l = await pedir('equipes', {}, s);
  const c = cor(); const E = l.filter(x => x.v.j);
  return h('div.pag', h('h1', 'Equipes'), E.length ? [h('div.g2', bloco('Ataque e defesa', quadro({ tipo: 'pontos', larg: 700, alt: 460, titulo: 'Ataque e defesa por 100 posses', pontos: E.map(x => ({ x: x.v.ortg, y: x.v.drtg, rot: x.sigla, cor: c.cat[0], dica: [x.nome, `ORtg ${fmt(x.v.ortg)}, DRtg ${fmt(x.v.drtg)}`, `Net ${sinal(x.v.net)}`] })), rx: 'ORtg (pontos feitos por 100 posses)', ry: 'DRtg (pontos sofridos; menor é melhor)', medx: E.reduce((a, x) => a + x.v.ortg, 0) / E.length, medy: E.reduce((a, x) => a + x.v.drtg, 0) / E.length })),
    bloco('Net Rating', quadro({ tipo: 'barras', larg: 620, alt: 560, titulo: 'Net Rating por equipe', barras: [...E].sort((a, b) => b.v.net - a.v.net).map(x => ({ r: x.sigla, v: x.v.net, cor: x.v.net >= 0 ? c.pos : c.neg, dica: [x.nome, 'Net ' + sinal(x.v.net)] })), fv: sinal }))),
  tabela({ id: 'equipes', titulo: 'Equipes', linhas: E, ordem: ['net', 'd'], ir: x => '#/equipe/' + x.time, comparar: v => comparar(v, EQ, x => x.nome), colunas: [{ k: 'nome', r: 'Equipe', t: (v, x) => linkT(x.time, 1) }, ...EQ.map(k => ({ k }))] })] : vazio('Sem jogos neste recorte.'));
}

export async function equipe({ id, q, sinal: s, titulo }) {
  let modo = q.get('modo') || 'jogo'; id = +id;
  let [d, vv] = await Promise.all([pedir('equipe/' + id, { modo }, s), est.ctx.corte ? null : api('aovivo/ultimo', { sinal: s }).catch(() => null)]); const viv = lidosAoVivo(vv?.dia, vv?.placares), e = d.equipe, c = d.class || {}; titulo(e.nome);
  const abas = { geral: 'Visão geral', elenco: 'Elenco', jogos: 'Jogos', formacoes: 'Formações', lesoes: 'Lesões', mov: 'Movimentações', notas: 'Anotações' };
  const pos = k => { const v = d.liga.filter(x => typeof x.v[k] === 'number').sort((a, b) => ['drtg', 'tovp', 'oefg', 'oftr', 'ptsc', 'tov'].includes(k) ? a.v[k] - b.v[k] : b.v[k] - a.v[k]); return v.findIndex(x => x.time === id) + 1; };
  const area = vivo(k => ({ geral, elenco, jogos, formacoes, lesoes, mov, notas: () => notas('equipe/' + id, e.nome) })[k]());
  const g = guias(Object.entries(abas), abas[q.get('aba')] ? q.get('aba') : 'geral', k => { novaQuery({ aba: k === 'geral' ? '' : k }); area.ir(k); });
  return h('div.pag', marca(id), h('header.cab', logo(id, 'g', 'Logo de ' + e.nome), h('div.dados', h('h1', e.nome), h('p', c.v !== undefined ? `${c.v} vitórias e ${c.d} derrotas, ${c.posConf}º no ${c.conf === 'East' ? 'Leste' : 'Oeste'}, ${c.posDiv}º na divisão ${c.div}. Últimos dez: ${c.u10}.` : ''), h('p.nota', d.descricao + '.')), h('div.linha', botaoFav('equipe', id, e.nome), h('a.bt', { href: '#/arremessos?time=' + id }, 'Ver arremessos'))), g, area);
  async function mov() { const { tabTrans } = await import('./pg_avanc.js'), t = await pedir('avancado', { tabela: 'transacoes', time: id }); return t.aviso ? h('p.aviso', t.aviso) : t.linhas.length ? [tabTrans(t.linhas, 1), h('p.nota', 'Notas publicadas pela ESPN desde janeiro de 2026, traduzidas por regras fixas. Passe o mouse para ver o texto original.')] : vazio('Sem movimentações publicadas no recorte.'); }
  function geral() {
    if (!d.v?.j) return vazio('Sem jogos neste recorte.');
    const n = d.liga.length, f = (t, ks) => bloco(t, h('table', h('thead', h('tr', ['Fator', 'Equipe', 'Liga', 'Posição'].map((x, i) => h('th', { class: i ? 'num' : '' }, x)))), h('tbody', ks.map(k => h('tr', h('td', dica(k), rot(k)), h('td.num', valor(k, d.v[k])), h('td.num', valor(k, d.liga.reduce((a, x) => a + (x.v[k] || 0), 0) / n)), h('td.num', `${pos(k)}º de ${n}`))))));
    const J = d.jogos.filter(j => j.final && j.fase !== 'PI').map(j => ({ data: j.data, y: (j.pc - j.pf) * (j.casa === id ? 1 : -1), j })); let ac = 0;
    return [nums(['ortg', 'drtg', 'net', 'pace', 'pts', 'ptsc', 'ts'].map(k => [k, d.v[k], `${pos(k)}º de ${n}`])), h('div.g2', f('Four Factors no ataque', ['efg', 'tovp', 'orbp', 'ftr']), f('Four Factors na defesa', ['oefg', 'otovp', 'drbp', 'oftr'])),
      J.length > 1 && bloco('Saldo acumulado na temporada', quadro({ tipo: 'linhas', alt: 280, titulo: `${e.nome}: saldo acumulado de pontos`, series: [{ r: 'Saldo', cor: cor().cat[0], p: J.map((x, i) => ({ x: i, y: ac += x.y, dica: `${sinal(ac, 0)} (${sinal(x.y, 0)} no jogo)` })) }], xt: datas(J), fdx: i => dataBR(J[i].data), ref: 0, marcas: false })), h('div.g2', bloco('Últimos resultados', h('div.jogos', J.slice(-6).reverse().map(x => cartaoJogo(x.j)))), bloco('Próximos jogos', h('div.jogos', d.jogos.filter(j => !j.final).slice(0, 6).map(j => cartaoJogo(j, viv.get(j.id))))))];
  }
  function elenco() {
    const a = h('div'), pinta = () => trocar(a, tabela({ id: 'elenco', linhas: d.elenco, ordem: ['mint', 'd'], ir: l => '#/jogador/' + l.pid, comparar: v => comparar(v, ['j', 'min', 'pts', 'reb', 'ast', 'ts', 'usg', 'net', 'gs'], l => l.nome), colunas: [{ k: 'nome', r: 'Atleta', t: (v, l) => h('span.nome', foto(l.pid, l.nome), linkJ(l.pid, l.nome)) }, { k: 'pos', r: 'Pos.' }, { k: 'idade', r: 'Idade', n: 1 }, { k: 'times', r: 'Outras equipes', v: l => l.times.filter(t => t !== id).map(t => eq(t).sigla).join(', ') }, ...['j', 'tit', 'mint', 'min', 'pts', 'reb', 'ast', 'stl', 'blk', 'tov', 'fg3', 'ts', 'usg', 'net', 'onoff', 'gs'].map(k => ({ k }))] })); pinta();
    return bloco('Elenco com participação', segs(MODO, modo, async m => { modo = m; try { d = await pedir('equipe/' + id, { modo }); pinta(); } catch (x) { falhar(x); } }, 'Base'), a, h('p.nota', 'Para atletas negociados, os números reúnem todas as equipes da temporada. O perfil separa cada uma.'));
  }
  function jogos() { return bloco('Calendário e resultados', tabJogos(d.jogos, id)); }
  function formacoes() {
    let tam = 5, min = 50, fecha = false, A = 0, B = 0; const a = vivo(async () => tabFormacoes(await pedir('formacoes', { time: id, tam, min, fecha: fecha ? 1 : '' }))); a.ir();
    return bloco('Formações', h('div.linha.fim', segs({ 2: 'Duplas', 3: 'Trios', 4: 'Quartetos', 5: 'Quintetos' }, 5, v => { tam = +v; a.ir(); }, 'Tamanho'), campo('Mínimo de posses', h('input', { type: 'number', value: 50, min: 1, onchange: x => { min = +x.target.value; a.ir(); } })), h('a.bt', { href: '#/formacoes?time=' + id }, 'Comparar com e sem dois atletas')), a);
  }
  async function lesoes() { const { tabLesoes, comChanceDeJogar } = await import('./pg_prev.js'), l = comChanceDeJogar(await pedir('lesoes')); return bloco('Situação do elenco em ' + dataBR(l.ref), tabLesoes(l.linhas.filter(x => x.time === id))); }
}
export const marca = id => { const i = logo(id, ''); if (i.tagName !== 'IMG') return null; i.setAttribute('class', 'marcadagua'); return i; };
export function tabJogos(l, id) {
  return tabela({ id: id ? 'jogos-equipe' : 'jogos', linhas: l, ordem: id ? null : ['data', 'd'], ir: j => j.final ? '#/jogo/' + j.id : '#/previsoes/' + j.id, colunas: [{ k: 'data', r: 'Data', t: v => dataBR(v) }, { k: 'inicio', r: 'Brasília', f: v => hora(v) || '–' }, { k: 'fase', r: 'Fase', f: v => FASES[v] }, { k: 'fora', r: 'Visitante', v: j => eq(j.fora).sigla, t: (v, j) => linkT(j.fora) }, { k: 'pl', r: 'Placar', v: j => j.final ? `${j.pf} × ${j.pc}${j.pror ? ' (' + (j.pror > 1 ? j.pror : '') + 'P)' : ''}` : 'A jogar' }, { k: 'casa', r: 'Mandante', v: j => eq(j.casa).sigla, t: (v, j) => linkT(j.casa) }, { k: 'venc', r: 'Vencedor', v: j => j.final ? eq(j.pc > j.pf ? j.casa : j.fora).sigla : '', t: (v, j) => j.final ? linkT(j.pc > j.pf ? j.casa : j.fora) : '' }, id && { k: 'saldo', r: 'Saldo', n: 1, v: j => j.final ? (j.pc - j.pf) * (j.casa === id ? 1 : -1) : null, f: v => sinal(v, 0) }].filter(Boolean) });
}

export async function classificacao({ q, sinal: s }) {
  let mostra = q.get('por') || 'conf'; const d = await pedir('classificacao', {}, s);
  const cols = k => [{ k, r: '#', n: 1 }, { k: 'nome', r: 'Equipe', t: (v, l) => linkT(l.time, 1) }, { k: 'v', r: 'V', n: 1 }, { k: 'd', r: 'D', n: 1, inv: 1 }, { k: 'pct', r: 'Aprov.', n: 1, f: v => fmt(v * 100) + '%' }, { k: 'gb', r: 'JA', n: 1, f: v => v ? fmt(v) : '–', d: 'Jogos atrás do líder da conferência.' }, { k: 'casa', r: 'Casa' }, { k: 'fora', r: 'Fora' }, { k: 'cf', r: 'Conf.', v: l => `${l.confV}-${l.confD}` }, { k: 'u10', r: 'Últ. 10' }, { k: 'seq', r: 'Sequência' }, { k: 'saldo', r: 'Saldo', n: 1, t: net }];
  const area = h('div.pag'), pinta = () => { const gr = mostra === 'conf' ? [['Conferência Leste', l => l.conf === 'East'], ['Conferência Oeste', l => l.conf === 'West']] : mostra === 'div' ? [...new Set(d.linhas.map(l => l.div))].sort().map(x => ['Divisão ' + x, l => l.div === x]) : [['Classificação geral', () => true]]; const k = mostra === 'div' ? 'posDiv' : 'posConf';
    trocar(area, h('div', { class: mostra === 'liga' ? '' : 'g2 larga' }, gr.map(([t, f]) => bloco(t, tabSimples(mostra === 'liga' ? cols('n').map(c => c.k === 'n' ? { ...c, v: l => d.linhas.indexOf(l) + 1 } : c) : cols(k), d.linhas.filter(f), { ordem: mostra === 'liga' ? null : [k, 'a'], classe: l => mostra === 'conf' && (l.posConf === 6 || l.posConf === 10) ? 'corte' : '', lim: 30 }))))); }; pinta();
  const mover = n => { const x = new Date((d.ate || est.ctx.corte) + 'T12:00Z'); x.setUTCDate(x.getUTCDate() + n); contexto({ corte: x.toISOString().slice(0, 10) }); };
  return h('div.pag', h('header.linha', h('h1', 'Classificação'), h('span.esp.fraco', `Resultados até ${dataBR(d.ate)}`)),
    bloco('Máquina do tempo', h('div.linha.fim', campo('Reconstruir até', h('input', { type: 'date', value: est.ctx.corte || d.ate, onchange: e => contexto({ corte: e.target.value }) })), h('button.bt', { onclick: () => mover(-7) }, 'Voltar 7 dias'), h('button.bt', { onclick: () => mover(-1) }, 'Voltar 1 dia'), h('button.bt', { onclick: () => mover(1) }, 'Avançar 1 dia'), h('button.bt', { disabled: !d.limiteTrocas, onclick: () => contexto({ corte: d.limiteTrocas }) }, d.limiteTrocas ? `Limite de trocas (${dataBR(d.limiteTrocas)})` : 'Limite de trocas não informado'), est.ctx.corte && h('button.bt.p', { onclick: () => contexto({ corte: '' }) }, 'Voltar ao presente')), h('p.nota', 'A data vira o corte de todo o aplicativo: nenhuma tela mostra resultado posterior a ela.')),
    segs({ conf: 'Conferência', div: 'Divisão', liga: 'Geral' }, mostra, v => { mostra = v; novaQuery({ por: v }); pinta(); }, 'Agrupar'), area, h('p.nota', 'As linhas marcam 6º (vaga direta) e 10º (play-in). O desempate aqui usa aproveitamento, confronto direto e campanha na conferência; os critérios oficiais completos têm mais etapas.'));
}

export async function calendario({ q, sinal: s }) {
  let time = q.get('time') || '', dia = q.get('dia') || '', ver = q.get('ver') || 'dia';
  const [js, vv] = await Promise.all([pedir('jogos', {}, s), est.ctx.corte ? null : api('aovivo/ultimo', { sinal: s }).catch(() => null)]), viv = lidosAoVivo(vv?.dia, vv?.placares); const ds = [...new Set(js.map(j => j.data))]; const ult = js.filter(j => j.final).at(-1)?.data; if (!dia) dia = est.ctx.corte || ult || ds[0];
  const a = h('div.pag'); const pinta = () => {
    novaQuery({ time, dia, ver }); const l = js.filter(j => !time || j.casa === +time || j.fora === +time);
    if (ver === 'lista') return trocar(a, tabJogos(l));
    const doDia = l.filter(j => j.data === dia), i = ds.indexOf(dia), vai = n => { const v = ds.filter(x => n > 0 ? x > dia : x < dia); dia = (n > 0 ? v[0] : v.at(-1)) || dia; pinta(); };
    trocar(a, h('div.linha', h('button.bt', { onclick: () => vai(-1) }, '‹ Anterior'), h('input', { type: 'date', value: dia, 'aria-label': 'Data', onchange: e => { dia = e.target.value; pinta(); } }), h('button.bt', { onclick: () => vai(1) }, 'Próximo ›'), h('span.fraco', `${doDia.length} ${doDia.length === 1 ? 'jogo' : 'jogos'}`)), doDia.length ? h('div.jogos', doDia.map(j => cartaoJogo(j, viv.get(j.id)))) : vazio('Nenhum jogo nesta data com estes filtros.'));
  };
  pinta(); return h('div.pag', h('h1', 'Jogos e resultados'), h('div.linha.fim', segs({ dia: 'Por dia', lista: 'Lista completa' }, ver, v => { ver = v; pinta(); }, 'Visualização'), campo('Equipe', selTime(time, v => { time = v || ''; pinta(); }, 'Todas'))), a, h('p.nota', `Horários de Brasília. ${clique()} em um jogo encerrado para abrir a central pós-jogo ou em um futuro para ver a previsão.`));
}

// todos os jogos entre as duas franquias na base, por temporada e fase
function passado(A, B) {
  const a = vivo(async () => {
    const r = await pedir('retrospecto', { a: A, b: B }), D = r.duelos, S = (v, k) => v.reduce((s, x) => s + x[k], 0), placar = v => `${S(v, 'va')} × ${S(v, 'vb')}`, po = D.filter(x => x.fase === 'PO'), n = S(D, 'va') + S(D, 'vb'), sA = eq(A).sigla, sB = eq(B).sigla;
    if (!n) return h('p.nota', 'Nenhum jogo entre as duas na base.');
    const maior = j => j ? h('a', { href: '#/jogo/' + j.id }, `${Math.max(j.pc, j.pf)} a ${Math.min(j.pc, j.pf)}`) : 'Nenhuma', dia = j => j ? 'em ' + dataBR(j.data) : null;
    return [nums([['Todos os jogos', placar(D), `${n} jogos`], ['Temporada regular', placar(D.filter(x => x.fase === 'RS'))], ['Playoffs', po.length ? placar(po) : 'Nenhum', po.length ? `${po.length} ${po.length > 1 ? 'séries' : 'série'}` : null], ['Média de pontos', `${fmt(S(D, 'pa') / n)} × ${fmt(S(D, 'pb') / n)}`], [`Maior vitória ${sA}`, maior(r.maiorA), dia(r.maiorA)], [`Maior vitória ${sB}`, maior(r.maiorB), dia(r.maiorB)]]),
      tabela({ id: 'retrospecto', alto: '420px', linhas: D, colunas: [{ k: 'ano', r: 'Temporada', f: nomeTemp }, { k: 'fase', r: 'Fase', f: v => FASES[v] }, { k: 'va', r: 'Vitórias ' + sA, n: 1 }, { k: 'vb', r: 'Vitórias ' + sB, n: 1 }, { k: 'dif', r: 'Saldo por jogo ' + sA, n: 1, v: x => (x.pa - x.pb) / (x.va + x.vb), f: v => sinal(v) }] }),
      h('p.nota', `${r.falta ? 'Só com as temporadas que estão neste aparelho' : `Desde ${nomeTemp(r.desde)}`}, até a temporada escolhida no topo. Franquias que mudaram de cidade levam o histórico junto.`)];
  }); a.ir();
  return bloco('Histórico entre as equipes', a);
}
export async function confrontos({ q }) {
  const v = times(); let A = +q.get('a') || v[0]?.id, B = +q.get('b') || v[1]?.id;
  const a = vivo(async () => {
    novaQuery({ a: A, b: B }); if (A === B) return h('p.aviso', 'Escolha duas equipes diferentes.');
    const [j, e] = await Promise.all([pedir('jogos', { fase: 'TODAS', time: A, contra: B }), pedir('equipes')]); const f = j.filter(x => x.final), va = f.filter(x => (x.pc > x.pf) === (x.casa === A)).length, x = e.find(y => y.time === A), y = e.find(z => z.time === B);
    const { ladoALado } = await import('./nucleo.js');
    return [h('div.cab', { style: 'justify-content:center' }, logo(A, 'g'), h('h2', { style: 'font-size:1.8rem' }, `${va} × ${f.length - va}`), logo(B, 'g')), h('p.nota', { style: 'text-align:center;margin:auto' }, `Vitórias de ${eq(A).nome} e de ${eq(B).nome} em ${nomeTemp(est.ctx.ano)}, em todas as fases.`), h('div.g2', bloco('Jogos', j.length ? tabJogos(j, A) : vazio('As equipes não se enfrentam nesta temporada.')), bloco('Números na temporada', x && y ? ladoALado([x, y], ['v', 'd', 'ortg', 'drtg', 'net', 'pace', 'efg', 'tovp', 'orbp', 'ftr', 'oefg', 'otovp', 'drbp', 'oftr', 'fg3', 'tpar'], l => l.sigla) : vazio('Sem jogos no recorte.'))), h('a.bt', { href: `#/studio/plano?atk=${A}&def=${B}`, style: 'justify-self:start' }, 'Abrir plano de jogo'), passado(A, B)];
  }); a.ir();
  return h('div.pag', h('h1', 'Confronto direto'), h('div.linha.fim', campo('Equipe A', selTime(A, v => { A = v; a.ir(); })), campo('Equipe B', selTime(B, v => { B = v; a.ir(); }))), a);
}

export async function historico({ sinal: s }) {
  const c = await api('campeoes' + (est.ctx.corte ? '?corte=' + est.ctx.corte : ''), { sinal: s }), N = [['mvp', 'MVP'], ['finais', 'MVP das Finais'], ['dpoy', 'Defensor'], ['roy', 'Novato'], ['sexto', 'Sexto homem'], ['mip', 'Mais evoluiu']];
  return h('div.pag', h('h1', 'Prêmios e campeões'), bloco('Campeões', tabela({ id: 'campeoes', linhas: c.campeoes, colunas: [{ k: 'ano', r: 'Temporada', t: nomeTemp }, { k: 'time', r: 'Campeão', t: (v, l) => h('span.nome', logo(l.timeId), v) }, { k: 'placar', r: 'Final' }, { k: 'vice', r: 'Vice', t: (v, l) => h('span.nome', logo(l.viceId), v) }, { k: 'leste', r: 'Campeão do Leste' }, { k: 'oeste', r: 'Campeão do Oeste' }] }), h('p.nota', 'Calculado pelos resultados dos playoffs na base.')),
    bloco('Prêmios individuais oficiais', tabela({ id: 'premios-of', linhas: c.premios, colunas: [{ k: 'ano', r: 'Temporada', t: nomeTemp }, ...N.map(([k, r]) => ({ k, r }))] }), h('p.nota', c.fonte)), h('a.bt', { href: '#/studio/premios', style: 'justify-self:start' }, 'Ver corridas estimadas da temporada'));
}
