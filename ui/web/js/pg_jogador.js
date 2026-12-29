import { h, maq, api, pedir, est, eq, qs, logo, foto, linkJ, linkT, fmt, sinal, valor, rot, dica, METS, INDISP, dataBR, nomeTemp, bloco, vazio, tabela, tabSimples, nums, segs, opcoes, campo, numero, guias, vivo, botaoFav, menu, notas, docs, salvarDoc, falhar, avisar, comparar, ladoALado, janela, selAtleta, trocar, marcar, FASES, adiar } from './nucleo.js';
import { quadro, cor } from './graf.js';
import { moduloArremessos } from './arremessos.js';
import { novaQuery, limitarTemporadas, contexto } from './app.js';
import { faltaTemporada } from './coleta.js';

export const STATUS = { Out: 'Fora', Doubtful: 'Improvável', Questionable: 'Dúvida', Probable: 'Provável', Available: 'Disponível' };
export const POSN = { G: 'Armador ou ala-armador (G)', F: 'Ala ou ala-pivô (F)', C: 'Pivô (C)', PG: 'Armador (PG)', SG: 'Ala-armador (SG)', SF: 'Ala (SF)', PF: 'Ala-pivô (PF)' };
const PAIS = { USA: 'Estados Unidos', Serbia: 'Sérvia', France: 'França', Germany: 'Alemanha', Spain: 'Espanha', Australia: 'Austrália', Canada: 'Canadá', Slovenia: 'Eslovênia', Greece: 'Grécia', Turkey: 'Turquia', Croatia: 'Croácia', Lithuania: 'Lituânia', Latvia: 'Letônia', Cameroon: 'Camarões', 'Dominican Republic': 'República Dominicana', Brazil: 'Brasil', Italy: 'Itália', Japan: 'Japão', Switzerland: 'Suíça', Finland: 'Finlândia', 'United Kingdom': 'Reino Unido', Nigeria: 'Nigéria', Sudan: 'Sudão', 'South Sudan': 'Sudão do Sul', Ukraine: 'Ucrânia', Georgia: 'Geórgia', Montenegro: 'Montenegro', 'Bosnia and Herzegovina': 'Bósnia e Herzegovina', Belgium: 'Bélgica', Poland: 'Polônia', 'Czech Republic': 'Tchéquia', Russia: 'Rússia', China: 'China', Austria: 'Áustria', Netherlands: 'Países Baixos', Mexico: 'México', 'Democratic Republic of the Congo': 'RD Congo', DRC: 'RD Congo', 'The Bahamas': 'Bahamas', Bahamas: 'Bahamas', Jamaica: 'Jamaica', Israel: 'Israel', Portugal: 'Portugal', Argentina: 'Argentina', Sweden: 'Suécia', Denmark: 'Dinamarca' };
export const MODO = { jogo: 'Por jogo', total: 'Totais', p36: 'Por 36 min', p100: 'Por 100 posses' };
export const GRUPOS = {
  Tradicional: ['j', 'tit', 'min', 'pts', 'reb', 'orb', 'drb', 'ast', 'stl', 'blk', 'tov', 'pf', 'fgm', 'fga', 'fg', 'fg3m', 'fg3a', 'fg3', 'ftm', 'fta', 'ft', 'pm', 'dd', 'td'],
  Eficiência: ['ts', 'tsrel', 'efg', 'usg', 'astp', 'asttov', 'tovp', 'tpar', 'ftr', 'orbp', 'drbp', 'rebp', 'stlp', 'blkp', 'gs'],
  Impacto: ['posses', 'ortg', 'drtg', 'net', 'offnet', 'onoff', 'pace', 'rapm', 'orapm', 'drapm', 'bpm', 'obpm', 'dbpm', 'war'],
  Arremesso: ['faro', 'paro', 'fmedia', 'pmedia', 'fcanto', 'pcanto', 'tpar', 'fg3', 'fpull3', 'ppull3', 'fmov3', 'pmov3'],
};
export const percentil = (k, p, medio) => { const c = cor(); return [h('span', dica(k), rot(k)), h('div.barra', { role: 'img', 'aria-label': `Percentil ${fmt(p, 0)}` }, h('i', { style: `width:${Math.max(1, p)}%;background:${p >= 50 ? c.pos : c.neg}` })), h('span', { title: medio !== undefined ? 'Média ponderada da posição: ' + valor(k, medio) : null }, fmt(p, 0))]; };
export const lesaoTexto = l => !l ? null : `${STATUS[l.status] || l.status}${l.regiao ? ', ' + l.regiao.toLowerCase() : ''}`;

function tabCarreira(d) {
  const l = d.carreira.map(x => ({ ...x, v: { ...x.v } }));
  return bloco('Carreira por temporada e equipe', tabela({ id: 'carreira', linhas: l, ordem: ['ano', 'd'], colunas: [{ k: 'ano', r: 'Temporada', t: v => nomeTemp(v), n: 0 }, { k: 'fase', r: 'Fase', f: v => FASES[v] }, { k: 'sigla', r: 'Equipe' }, { k: 'idade', r: 'Idade', n: 1 }, ...['j', 'min', 'pts', 'reb', 'ast', 'stl', 'blk', 'tov', 'fg', 'fg3', 'ft', 'ts'].map(k => ({ k }))] }), h('p.nota', 'Médias por jogo. A base começa em 1996–97.'));
}
export async function jogador({ id, q, sinal: s, titulo }) {
  const modo = q.get('modo') || 'jogo';
  let d = await pedir('jogador/' + id, { modo }, s);
  if (!d.participou) { // só temporadas com participação confirmada podem ser escolhidas
    const inst = d.anos.filter(a => est.info.temporadas.some(t => t.ano === a && t.instalada));
    if (!inst.length) return faltaTemporada(est.info.temporadas.find(t => t.ano === d.anos.at(-1)), d.nome, h('p.nota', `As temporadas de ${d.nome} não estão neste ${maq()}. Baixe ${d.anos.length > 1 ? 'uma delas' : 'a temporada'} para abrir a página completa.`), tabCarreira(d));
    const de = est.ctx.ano; await contexto({ ano: inst.reduce((a, b) => Math.abs(b - de) < Math.abs(a - de) ? b : a), corte: '' });
    avisar(`${d.nome} não atuou em ${nomeTemp(de)}. Mostrando ${nomeTemp(est.ctx.ano)}.`); return document.querySelector('#conteudo .pag') || h('div');
  }
  titulo(d.nome); setTimeout(() => limitarTemporadas(d.anos));
  const b = d.bio || {}, tms = d.times?.length ? d.times : [{ time: b.time }], tm = tms.at(-1).time;
  const drf = d.draft, dados = [b.camisa && 'Camisa ' + b.camisa, d.idade && d.idade + ' anos', b.altura && fmt(b.altura / 100, 2) + ' m', b.peso && fmt(b.peso, 0) + ' kg', PAIS[b.pais] || b.pais, b.origem && 'Origem: ' + b.origem].filter(Boolean);
  const abas = { geral: 'Visão geral', estatisticas: 'Estatísticas', arremessos: 'Arremessos', evolucao: 'Evolução', jogos: 'Jogos', jogadas: 'Jogadas', scouting: 'Scouting', conquistas: 'Conquistas', formacoes: 'Formações' };
  const area = vivo(k => ({ geral, estatisticas, arremessos: () => bloco('Arremessos', moduloArremessos(d.pid, d.nome, d.anos)), evolucao, jogos, jogadas: async () => (await import('./pg_avanc.js')).abaJogador(d.pid), scouting, conquistas, formacoes })[k]());
  const g = guias(Object.entries(abas), abas[q.get('aba')] ? q.get('aba') : 'geral', k => { novaQuery({ aba: k === 'geral' ? '' : k }); area.ir(k); });
  const pagina = h('div.pag', h('header.cab', foto(d.pid, d.nome, 'g'),
    h('div.dados', h('h1', d.nome), h('div.linha', tms.map(t => h('span.nome', logo(t.time), h('a', { href: '#/equipe/' + t.time }, eq(t.time).nome || '–'))), h('span', d.posicoes.map(p => POSN[p] || p).join(', '))), h('p.nota', dados.join(', ')),
      h('p.nota', drf ? `Draft de ${drf.ano}: ${drf.pick}ª escolha geral, rodada ${drf.rod}, ${eq(drf.time).nome || 'equipe anterior'}${drf.origem ? ', vindo de ' + drf.origem : ''}.` : 'Não escolhido no draft ou sem registro na fonte.', ` ${d.anos.length} ${d.anos.length > 1 ? 'temporadas' : 'temporada'} na base.`),
      h('p', d.lesao && d.lesao.status !== 'Available' && !d.lesao.voltou ? h('span.tag', { class: 'ruim' }, `${lesaoTexto(d.lesao)}. Boletim de ${dataBR(d.lesao.data)}${d.lesao.vencido ? ' (vencido)' : ''}. ${d.lesao.dias ? `Fora há ${d.lesao.dias} ${d.lesao.dias === 1 ? 'dia' : 'dias'}. ` : ''}${d.lesao.tipico ? `Casos parecidos: ${d.lesao.acima ? 'mais de ' : ''}${fmt(d.lesao.tipico, 0)} dias (mediana de ${d.lesao.nTipico}).` : 'Sem previsão de retorno publicada.'}`) : h('span.fraco', d.lesao ? `Boletim de ${dataBR(d.lesao.data)}: ${lesaoTexto(d.lesao)}.${d.lesao.voltou ? ' Voltou a atuar em ' + dataBR(d.lesao.voltou) + '.' : ''}` : 'Sem registro no boletim de lesões. Isso não confirma que esteja saudável.'))),
    h('div.linha', campo('Temporada', opcoes(d.anos.slice().reverse().map(a => [a, nomeTemp(a)]), est.ctx.ano, v => contexto({ ano: +v, corte: '' }))), botaoFav('jogador', d.pid, d.nome),
      menu('Ações', [{ r: 'Comparar com outro atleta', f: () => compararCom() }, { r: 'Adicionar a uma lista', f: () => adicionarLista(d.pid, d.nome) }, { r: 'Projetar a carreira', f: () => { location.hash = '#/studio/trajetorias?j=' + d.pid; } }, { r: 'Relatório de scouting', f: () => { location.hash = '#/relatorios?t=scouting&a=' + d.pid; } }, { r: 'Simular ausência', f: () => { location.hash = '#/lesoes?j=' + d.pid; } }]))),
    h('p.nota', d.descricao + '.'), !d.v && h('p.aviso', 'Sem atuações neste recorte. Mude a fase, o período ou a data de corte.'), g, area);
  return pagina;

  async function compararCom() {
    const t = await pedir('tabela', { modo }); const me = t.linhas.find(l => l.pid === d.pid); if (!me) return avisar('O atleta não tem jogos neste recorte.', true);
    const c = h('div'), j = janela('Comparar ' + d.nome, [selAtleta(a => { const o = t.linhas.find(l => l.pid === a.id); if (!o) return avisar(a.nome + ' não tem jogos neste recorte.', true); trocar(c, ladoALado([me, o], ['j', 'min', 'pts', 'reb', 'ast', 'stl', 'blk', 'tov', 'fg', 'fg3', 'ft', 'ts', 'efg', 'usg', 'astp', 'orbp', 'drbp', 'net', 'onoff', 'rapm', 'gs'], l => l.nome), h('p.linha', h('a.bt', { href: `#/relatorios?t=comparacao&a=${d.pid}&b=${a.id}`, onclick: () => j.close() }, 'Gerar relatório de comparação'))); }), c], [], 760);
  }
  function geral() {
    if (!d.v) return vazio('Sem números neste recorte.');
    const k = ['min', 'pts', 'reb', 'ast', 'ts', 'usg', 'net', 'gs'], p = d.pct?.p, js = d.jogos;
    return [nums([['j', d.v.j, d.v.tit + ' como titular'], ...k.map(x => [x, d.v[x], p && typeof p[x] === 'number' ? `percentil ${fmt(p[x], 0)}` : null])]),
      h('div.g2', bloco('Percentis na posição', p ? h('div.perc', ['pts', 'ts', 'usg', 'astp', 'tovp', 'orbp', 'drbp', 'stlp', 'blkp', 'fg3', 'tpar', 'net', 'rapm'].filter(x => typeof p[x] === 'number').map(x => percentil(x, p[x], d.pct.medio?.[x]))) : vazio('Minutos insuficientes para comparar.'), p && h('p.nota', `Comparado com ${d.pct.n} atletas da posição ${d.pct.pos} com pelo menos ${d.pct.minMinutos} minutos. 100 é sempre o melhor resultado.`)),
        bloco('Pontos por jogo', js.length > 1 ? quadro({ tipo: 'linhas', larg: 640, alt: 300, titulo: `${d.nome}: pontos por jogo`, series: serieMovel(js, l => l.a.pts), xt: datas(js), zero: true, ry: 'Pontos' }, { semMenu: true }) : vazio('É preciso ter dois jogos para traçar a evolução.'), h('div.leg', legMovel()))),
      times(), bloco('Últimas atuações', tabJogos(js.slice(-8)))];
  }
  function times() { // trocas: linhas por equipe e, separado, o consolidado
    if (!d.times || d.times.length < 2) return null;
    const ks = ['j', 'min', 'pts', 'reb', 'ast', 'fg', 'fg3', 'ts'];
    return bloco('Equipes na temporada', tabSimples([{ k: 'time', r: 'Equipe', t: (v, l) => l.total ? h('b', 'Consolidado') : linkT(v, 1) }, { k: 'de', r: 'De', f: dataBR }, { k: 'ate', r: 'Até', f: dataBR }, ...ks.map(k => ({ k }))], [...d.times, { total: 1, de: d.times[0].de, ate: d.times.at(-1).ate, v: d.v }]), h('p.nota', 'O consolidado reúne as linhas acima e não deve ser somado a elas.'));
  }
  function estatisticas() {
    const m = segs(MODO, modo, async v => { novaQuery({ modo: v === 'jogo' ? '' : v }); try { d = await pedir('jogador/' + id, { modo: v }); pinta(); } catch (e) { falhar(e); } }, 'Base dos números'), a = h('div', { style: 'display:grid;gap:16px' });
    const pinta = () => trocar(a, d.v ? Object.entries(GRUPOS).map(([n, ks]) => bloco(n, nums(ks.map(k => [k, d.v[k], typeof d.pct?.p?.[k] === 'number' ? `percentil ${fmt(d.pct.p[k], 0)}` : null])))) : vazio('Sem números neste recorte.'), times(), h('p.nota', INDISP)); pinta();
    const c = tabCarreira(d); return [h('div.linha', m), a, c];
  }
  function evolucao() {
    let k = 'pts'; const M = { pts: l => l.a.pts, reb: l => l.a.orb + l.a.drb, ast: l => l.a.ast, min: l => l.a.seg / 60, ts: l => l.ts, gs: l => l.gs, pm: l => l.a.pm, fg3m: l => l.a.fg3m }, a = h('div');
    const js = d.jogos, meses = {}; for (const j of js) (meses[j.data.slice(0, 7)] ||= []).push(j);
    const soma = (v, f) => v.reduce((s, j) => s + f(j), 0), med = (v, f) => soma(v, f) / v.length;
    const linM = Object.entries(meses).map(([m, v]) => ({ mes: m.slice(5) + '/' + m.slice(0, 4), v: { j: v.length, min: med(v, M.min), pts: med(v, M.pts), reb: med(v, M.reb), ast: med(v, M.ast), ts: 100 * soma(v, M.pts) / (2 * soma(v, j => j.a.fga + .44 * j.a.fta)) || null, gs: med(v, M.gs), pm: med(v, M.pm) } }));
    const car = d.carreira.filter(x => x.fase === 'RS'), anosC = [...new Set(car.map(x => x.ano))].map(y => { const v = car.filter(x => x.ano === y), J = soma(v, x => x.v.j), o = { ano: y, idade: v[0].idade, j: J }; for (const m of ['min', 'pts', 'reb', 'ast', 'ts']) o[m] = soma(v, x => (x.v[m] || 0) * x.v.j) / J; return o; });
    const salto = anosC.map((x, i) => i ? { ano: x.ano, dp: x.pts - anosC[i - 1].pts, dt: x.ts - anosC[i - 1].ts, dm: x.min - anosC[i - 1].min, j: Math.min(x.j, anosC[i - 1].j) } : null).filter(x => x && x.j >= 20 && x.dp >= 4 && x.dt > -1.5);
    const ver = () => trocar(a, js.length > 1 ? quadro({ tipo: 'linhas', titulo: `${d.nome}: ${rot(k)} por jogo`, series: serieMovel(js, M[k]), xt: datas(js), ry: rot(k), fv: v => valor(k, v) }) : vazio('É preciso ter dois jogos para traçar a evolução.'), h('div.leg', legMovel())); ver();
    return [bloco('Jogo a jogo', segs(Object.keys(M).map(x => [x, rot(x)]), k, v => { k = v; ver(); }, 'Indicador'), a), h('div.g2', bloco('Evolução mensal', tabSimples([{ k: 'mes', r: 'Mês' }, ...['j', 'min', 'pts', 'reb', 'ast', 'ts', 'gs', 'pm'].map(k => ({ k }))], linM)),
      bloco('Por idade e ano de carreira', tabSimples([{ k: 'ano', r: 'Temporada', f: nomeTemp }, { k: 'n', r: 'Ano na liga', n: 1, v: l => anosC.indexOf(l) + 1 }, { k: 'idade', r: 'Idade', n: 1 }, ...['j', 'min', 'pts', 'reb', 'ast', 'ts'].map(k => ({ k, v: l => l[k] }))], anosC), d.anos[0] === 1996 && h('p.nota', 'A base começa em 1996–97; o ano na liga pode estar subestimado.'))),
      bloco('Saltos de produção', salto.length ? h('ul.lista', salto.map(x => h('li', h('b', nomeTemp(x.ano)), `${sinal(x.dp)} pontos por jogo, ${sinal(x.dt)} em TS% e ${sinal(x.dm)} minutos em relação à temporada anterior.`))) : h('p.nota', 'Nenhuma temporada teve ganho de 4 pontos por jogo sem perda relevante de TS% (mínimo de 20 jogos nas duas).'), h('a.bt', { href: '#/studio/trajetorias?j=' + d.pid, style: 'justify-self:start' }, 'Ver comparáveis e projeção'))];
  }
  function tabJogos(js) {
    return tabela({ id: 'jogos-atleta', linhas: js, ordem: ['data', 'd'], colunas: [{ k: 'data', r: 'Data', t: (v, l) => h('a', { href: '#/jogo/' + l.a.jogo }, dataBR(v)) }, { k: 'adv', r: 'Adversário', v: l => eq(l.adv).sigla || String(l.adv), t: (v, l) => h('span.nome', l.casa ? 'vs.' : 'em', logo(l.adv), v) }, { k: 'time', r: 'Equipe', v: l => eq(l.a.time).sigla }, { k: 'r', r: 'Resultado', v: l => (l.venceu ? 'V ' : 'D ') + l.placar }, { k: 'min', v: l => l.a.seg / 60 }, ...[['pts', l => l.a.pts], ['reb', l => l.a.orb + l.a.drb], ['ast', l => l.a.ast], ['stl', l => l.a.stl], ['blk', l => l.a.blk], ['tov', l => l.a.tov]].map(([k, v]) => ({ k, v, f: x => fmt(x, 0) })), { k: 'fg', r: 'Quadra', v: l => `${l.a.fgm}/${l.a.fga}`, n: 0, f: v => v }, { k: 'fg3', r: '3 pts', v: l => `${l.a.fg3m}/${l.a.fg3a}`, n: 0, f: v => v }, { k: 'ft', r: 'LL', v: l => `${l.a.ftm}/${l.a.fta}`, n: 0, f: v => v }, { k: 'ts', v: l => l.ts }, { k: 'gs', v: l => l.gs }, { k: 'pm', v: l => l.a.pm, f: v => sinal(v, 0) }] });
  }
  function jogos() { return bloco(`Jogos (${d.jogos.length})`, tabJogos(d.jogos)); }
  async function scouting() {
    const [p, t] = await Promise.all([pedir(`jogador/${id}/perfis`), pedir('tabela', {})]); const pc = p.percentis?.p || {};
    const ks = ['pts', 'ts', 'usg', 'astp', 'tovp', 'fg3', 'tpar', 'orbp', 'drbp', 'stlp', 'blkp', 'ftr', 'paro', 'pmedia', 'net'].filter(k => typeof pc[k] === 'number').sort((a, b) => pc[b] - pc[a]);
    const nota = (await docs('notas')).find(x => x.id === 'avaliacao-' + id)?.dados || {}, sv = adiar(() => salvarDoc('notas', 'avaliacao-' + id, nota).catch(falhar), 500);
    const conf = d.v ? (d.v.mint >= 1000 ? 'alta' : d.v.mint >= 400 ? 'média' : 'baixa') : 'baixa';
    return [h('div.g2', bloco('Perfis', p.perfis?.length ? h('ul.lista', p.perfis.map(x => h('li', h('div', h('b', x.nome), h('div.fraco', x.provas.map(y => `${rot(y.met)} no percentil ${fmt(y.pct, 0)}${y.inverso ? ' (quanto menor, melhor o encaixe)' : ''}`).join('; '))), h('span.esp', fmt(x.nota, 0))))) : vazio('Nenhum perfil atinge o mínimo neste recorte.'), h('p.nota', `Nota de 0 a 100 pela média ponderada dos percentis citados. Cobertura: ${p.percentis?.n || 0} atletas na posição. Confiança ${conf}, por ${fmt(d.v?.mint, 0)} minutos do atleta.`)),
      bloco('Forças e fraquezas', h('div.g3', h('div', h('h3', 'Forças'), h('div.perc', ks.slice(0, 5).filter(k => pc[k] >= 60).map(k => percentil(k, pc[k])))), h('div', h('h3', 'Fraquezas'), h('div.perc', ks.slice(-5).reverse().filter(k => pc[k] < 40).map(k => percentil(k, pc[k]))))), h('p.nota', typeof p.consistencia === 'number' ? `Consistência: o Game Score varia ${fmt(p.consistencia * 100, 0)}% em torno da média do atleta, em ${p.nConsistencia} jogos. Quanto menor, mais regular.` : 'Jogos insuficientes para medir consistência.'))),
      encaixe(t), bloco('Avaliação do analista', h('div.g3', ['Arremesso', 'Criação', 'Defesa', 'Físico', 'Decisão', 'Potencial'].map(c => campo(`${c}: ${nota[c] ?? '–'} de 10`, h('input', { type: 'range', min: 0, max: 10, step: .5, value: nota[c] ?? 5, oninput: e => { nota[c] = +e.target.value; e.target.parentNode.firstChild.textContent = `${c}: ${fmt(nota[c])} de 10`; sv(); } })))), h('p.nota', 'Estas notas são suas e ficam separadas dos cálculos.')),
      await notas('jogador/' + id, d.nome)];
  }
  function encaixe(t) {
    const P = ['usg', 'astp', 'tpar', 'drbp', 'blkp', 'stlp'], me = t.linhas.find(l => l.pid === d.pid); if (!me) return null;
    const res = Object.values(est.eq).filter(e => e.id !== tm).map(e => { // onde a equipe está abaixo da liga e o atleta acima
      const v = t.linhas.filter(l => l.time === e.id && l.v.mint > 100); if (!v.length) return null; const mm = v.reduce((s, l) => s + l.v.mint, 0); let n = 0; const mot = [];
      for (const k of P) { const time = v.reduce((s, l) => s + (l.v[k] || 0) * l.v.mint, 0) / mm, liga = media(t.linhas, k), dp = desvio(t.linhas, k, liga); if (!dp) continue; const falta = (liga - time) / dp, tem = ((me.v[k] ?? liga) - liga) / dp; const g = k === 'usg' ? -Math.max(0, tem) * Math.max(0, -falta) : falta * tem; n += g; if (g > .12) mot.push(rot(k)); }
      return { e: e.id, n, mot };
    }).filter(Boolean).sort((a, b) => b.n - a.n).slice(0, 8);
    return bloco('Compatibilidade com equipes', tabSimples([{ k: 'e', r: 'Equipe', t: v => linkT(v, 1) }, { k: 'n', r: 'Índice', n: 1, f: v => sinal(v, 2) }, { k: 'mot', r: 'Onde ajuda', f: v => v.join(', ') || 'Sem carência clara' }], res), h('p.nota', 'O índice cruza carências do elenco com pontos fortes do atleta em uso, criação, espaçamento, rebote e proteção. Não considera salário nem esquema tático.'));
  }
  async function conquistas() {
    const c = await api('campeoes' + (est.ctx.corte ? '?corte=' + est.ctx.corte : '')), N = { mvp: 'MVP', dpoy: 'Defensor do Ano', roy: 'Novato do Ano', sexto: 'Sexto Homem', mip: 'Jogador que Mais Evoluiu', finais: 'MVP das Finais' }; const pr = [];
    for (const a of c.premios) for (const [k, n] of Object.entries(N)) if (a[k] === d.nome) pr.push([a.ano, n]);
    const tit = c.campeoes.filter(x => d.carreira.some(y => y.ano === x.ano && y.time === x.timeId && y.fase === 'PO'));
    const max = (f, n) => { const j = d.jogos.reduce((a, b) => f(b.a) > (a ? f(a.a) : -1) ? b : a, null); return j ? [n, fmt(f(j.a), 0), dataBR(j.data) + ' vs. ' + (eq(j.adv).sigla || '')] : null; };
    return [h('div.g2', bloco('Prêmios individuais', pr.length ? h('ul.lista', pr.sort((a, b) => b[0] - a[0]).map(([a, n]) => h('li', h('b', nomeTemp(a)), n))) : h('p.nota', 'Nenhum dos seis prêmios da lista oficial compilada (1996–97 a 2025–26).'), h('p.nota', c.fonte)), bloco('Títulos', tit.length ? h('ul.lista', tit.map(x => h('li', logo(x.timeId), h('b', nomeTemp(x.ano)), x.time))) : h('p.nota', 'Nenhum título com participação nos playoffs na base.'))), bloco('Máximas do recorte', nums([max(a => a.pts, 'Pontos'), max(a => a.orb + a.drb, 'Rebotes'), max(a => a.ast, 'Assistências'), max(a => a.stl, 'Roubos'), max(a => a.blk, 'Tocos'), max(a => a.fg3m, 'Cestas de 3'), ['dd', d.v?.dd], ['td', d.v?.td]]))];
  }
  function formacoes() { let tam = 5; const a = vivo(async () => { const l = (await Promise.all(tms.map(t => pedir('formacoes', { time: t.time, com: d.pid, tam, min: tam > 3 ? 20 : 60 })))).flat(); return tabFormacoes(l); }); a.ir(); return bloco('Formações com ' + d.nome, segs({ 2: 'Duplas', 3: 'Trios', 4: 'Quartetos', 5: 'Quintetos' }, 5, v => { tam = +v; a.ir(); }, 'Tamanho'), a); }
}
const media = (l, k) => { let s = 0, m = 0; for (const x of l) if (typeof x.v[k] === 'number') { s += x.v[k] * x.v.mint; m += x.v.mint; } return s / m; };
const desvio = (l, k, u) => { let s = 0, m = 0; for (const x of l) if (typeof x.v[k] === 'number') { s += (x.v[k] - u) ** 2 * x.v.mint; m += x.v.mint; } return Math.sqrt(s / m); };
const legMovel = () => { const c = cor(); return [h('span', h('i', { style: `background:${c.meio}` }), 'Cada jogo'), h('span', h('i', { style: `background:${c.cat[0]}` }), 'Média móvel de 5 jogos')]; };
export const datas = js => { const p = Math.max(1, Math.ceil(js.length / 9)); return js.map((j, i) => ({ v: i, r: i % p ? '' : j.data.slice(8, 10) + '/' + j.data.slice(5, 7) })); };
export function serieMovel(js, f) { const c = cor(), v = js.map(f); return [{ r: 'No jogo', cor: mis(c), p: v.map((y, x) => ({ x, y: y ?? NaN })) }, { r: 'Média de 5', cor: c.cat[0], p: v.map((_, x) => { const z = v.slice(Math.max(0, x - 4), x + 1).filter(Number.isFinite); return { x, y: x >= 4 && z.length ? z.reduce((a, b) => a + b, 0) / z.length : NaN }; }) }]; }
const mis = c => c.meio;
export function tabFormacoes(l) {
  return h('div', tabela({ id: 'formacoes', linhas: l, ordem: ['posses', 'd'], colunas: [{ k: 'nomes', r: 'Atletas', larg: 1, v: x => x.nomes.join(', '), t: (v, x) => h('span', x.nomes.map((n, i) => [i ? ', ' : '', linkJ(x.pids[i], n)])) }, { k: 'time', r: 'Equipe', v: x => eq(x.time).sigla }, { k: 'jogos', r: 'Jogos', n: 1 }, { k: 'min', r: 'Min.', n: 1, f: v => fmt(v) }, { k: 'posses', r: 'Posses', n: 1, f: v => fmt(v, 0) }, { k: 'saldo', r: 'Saldo', n: 1, f: v => sinal(v, 0) }, { k: 'ortg', r: 'ORtg', n: 1, f: v => fmt(v), d: METS.ortg.d }, { k: 'drtg', r: 'DRtg', n: 1, f: v => fmt(v), inv: 1, d: METS.drtg.d }, { k: 'net', r: 'Net', n: 1, t: v => h('span', { class: v > 0 ? 'bom' : v < 0 ? 'ruim' : '' }, sinal(v)) }, { k: 'estimada', r: 'Posses estimadas', n: 1, f: v => fmt(v, 0) + '%', d: 'Parcela das posses em que a formação foi inferida, sem confirmação pelas substituições.' }] }));
}
export async function adicionarLista(pid, nome) {
  const ls = await docs('listas'); if (!ls.length) { avisar('Crie uma lista em Meu painel primeiro.', true); return; }
  const d = janela('Adicionar ' + nome, h('ul.lista', ls.map(l => h('li', h('button.bt', { onclick: async () => { if (!l.dados.atletas.some(a => a.id === pid)) { l.dados.atletas.push({ id: pid, nome }); await salvarDoc('listas', l.id, l.dados).catch(falhar); } d.close(); avisar(`${nome} está em ${l.dados.nome}.`); } }, l.dados.nome), h('span.fraco', l.dados.atletas.length + ' atletas')))));
}
