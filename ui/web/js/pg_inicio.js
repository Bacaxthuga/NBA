import { h, pedir, api, est, eq, logo, foto, linkJ, linkT, fmt, sinal, dataBR, hora, diaHora, quando, bloco, vazio, tabela, favs, salvarPref, pref, docs, salvarDoc, apagarDoc, novoId, pedirTexto, falhar, avisar, selAtleta, selTime, campo, vivo, nomeTemp, trocar, nums } from './nucleo.js';

/* Placares lidos ao vivo, por jogo: em andamento ou encerrados há poucos dias. */
export const lidosAoVivo = (dia, placares) => new Map(est.ctx.corte ? [] : [...(placares || []), ...(dia?.jogos || []).filter(j => j.status > 1)].map(j => [j.id, j]));
export function cartaoJogo(j, vivoJ) {
  if (j.final) vivoJ = null;
  const fim = j.final || vivoJ?.status === 3, f = j.final || vivoJ, pl = vivoJ || j, vC = pl.pc > pl.pf;
  const l = (id, p, venc) => [h('span.t', logo(id, '', ''), h(venc && fim ? 'b' : 'span', { style: 'font-size:1rem' }, eq(id).nome?.split(' ').at(-1) || '–')), h('b', { class: fim && !venc ? 'per' : '' }, f ? p : '')];
  const comecou = !j.final && !vivoJ && j.inicio && new Date(j.inicio) < Date.now() && !est.ctx.corte;
  return h('a.jg', { 'data-prev': j.final || vivoJ ? null : j.id, href: vivoJ && !j.final ? '#/aovivo/' + j.id : j.final ? '#/jogo/' + j.id : '#/previsoes/' + j.id, 'aria-label': `${eq(j.fora).nome} em ${eq(j.casa).nome}, ${dataBR(j.data)}` }, l(j.fora, pl.pf, !vC), l(j.casa, pl.pc, vC),
    h('small', vivoJ ? (fim ? `${dataBR(j.data)}, placar lido ao vivo` : vivoJ.texto) : j.final ? `${dataBR(j.data)}${j.pror ? `, ${j.pror > 1 ? j.pror + ' prorrogações' : 'prorrogação'}` : ''}` : j.inicio ? (comecou ? 'Começou em ' : '') + diaHora(j.inicio) + (comecou ? ', sem placar ainda' : '') : dataBR(j.data)));
}
/* Escreve a chance de vitória nos cartões de jogos ainda não disputados. */
export function comChances(el) {
  const v = [...el.querySelectorAll('[data-prev]')]; if (!v.length) return el;
  pedir('previsoes').then(p => v.forEach(c => {
    const x = p[c.dataset.prev]; if (typeof x?.casa !== 'number') return; const b = c.querySelectorAll('b'), casa = Math.round(x.casa);
    [100 - casa, casa].forEach((n, i) => { b[i].textContent = n + '%'; b[i].classList.toggle('per', n < 50); b[i].classList.add('chance'); });
    c.setAttribute('aria-label', `${c.getAttribute('aria-label')}. Chance do mandante: ${casa}%`); c.title = `Placar estimado: ${fmt(x.pf, 0)} × ${fmt(x.pc, 0)}`;
  })).catch(() => {}); return el;
}
const destaque = d => h('li', foto(d.pid, d.nome), h('div', h('div', linkJ(d.pid, d.nome)), h('span.fraco', eq(d.time).sigla || '')), h('span.esp', { style: 'text-align:right' }, h('a', { href: '#/jogo/' + d.jogo }, `${d.a.pts} pts, ${d.a.orb + d.a.drb} reb, ${d.a.ast} ast`), h('br'), h('span.fraco', 'Game Score ' + fmt(d.gs))));

export async function inicio({ sinal: s }) {
  const [p, tf] = await Promise.all([pedir('painel', {}, s), api('tarefas', { sinal: s })]), info = est.info.temporadas.find(t => t.ano === est.ctx.ano);
  const viv = lidosAoVivo(p.vivo, p.placares);
  const mini = c => h('div', h('h3', { style: 'padding:0 0 4px' }, c === 'East' ? 'Leste' : 'Oeste'), h('table', h('thead', h('tr', ['', 'Equipe', 'V', 'D', 'Últ. 10'].map((x, i) => h('th', { class: i > 1 ? 'num' : '' }, x)))), h('tbody', p.classificacao.filter(l => l.conf === c).sort((a, b) => a.posConf - b.posConf).slice(0, 10).map(l => h('tr', { class: l.posConf === 6 ? 'corte' : '' }, h('td.num', l.posConf), h('td', linkT(l.time)), h('td.num', l.v), h('td.num', l.d), h('td.num', l.u10))))));
  const ordem = j => viv.get(j.id)?.status === 2 ? 0 : j.final || viv.has(j.id) ? 2 : 1;
  const lidos = (p.semPlacar || []).filter(j => viv.get(j.id)?.status === 3); // a fonte das estatísticas ainda não traz estes jogos
  const fs = favs(), exec = tf.tarefas.map(t => ({ ...t, ult: tf.historico.find(x => x.tarefa === t.id) }));
  const alertas = p.alertas.filter(a => !a.lido);
  return h('div.pag', h('header.linha', h('h1', p.hoje.length ? `Jogos de ${dataBR(p.ref)}` : `Resultados até ${dataBR(p.ultimo)}`), h('span.esp.fraco', `${info?.nome}. Dados até ${dataBR(p.ultimo)}, coletados em ${quando(info?.geradoEm)}`)),
    p.hoje.length ? [comChances(h('div.jogos', [...p.hoje].sort((a, b) => ordem(a) - ordem(b) || (a.inicio || '').localeCompare(b.inicio || '')).map(j => cartaoJogo(j, viv.get(j.id))))), p.hoje.some(j => !j.final) && h('p.nota', 'Percentuais: chance de vitória estimada pelo modelo do aplicativo.')] : h('p.nota', est.ctx.ano === est.info.atual ? 'Não há jogos nesta data.' : 'A temporada escolhida já terminou.'),
    lidos.length ? bloco('Últimos placares', h('div.jogos', lidos.map(j => cartaoJogo(j, viv.get(j.id)))), h('p.nota', 'Lidos ao vivo. As estatísticas destes jogos entram quando a fonte publicar a rodada.')) : null,
    alertas.length ? bloco('Alertas', { acoes: [h('button.bt', { onclick: async e => { try { await api('alertas/lidos', { metodo: 'POST' }); e.target.closest('section').remove(); } catch (x) { falhar(x); } } }, 'Marcar como lidos')] }, h('ul.lista', alertas.map(a => h('li', h('span', a.texto), a.alvo && h('a.esp', { href: a.alvo }, 'Abrir'))))) : null,
    h('div.g2',
      bloco('Classificação', { acoes: [h('a.bt.n', { href: '#/classificacao' }, 'Ver completa')] }, h('div.g3', mini('East'), mini('West')), h('p.nota', 'A linha separa a vaga direta do play-in.')),
      bloco('Destaques de ' + dataBR(p.ultimo), { acoes: [h('a.bt.n', { href: '#/studio/boletim' }, 'Abrir boletim')] }, h('ul.lista', p.destaques.slice(0, 7).map(destaque)))),
    bloco('Resultados recentes', { acoes: [h('a.bt.n', { href: '#/calendario' }, 'Todos os jogos')] }, h('div.jogos', p.recentes.map(j => cartaoJogo(j)))),
    p.proximos.length ? bloco('Próximos jogos', comChances(h('div.jogos', p.proximos.map(j => cartaoJogo(j)))), h('p.nota', 'Datas e horários de Brasília. Jogos depois da meia-noite pertencem à rodada do dia anterior nos Estados Unidos.')) : null,
    h('div.g2', bloco('Favoritos', { acoes: [h('a.bt.n', { href: '#/painel' }, 'Meu painel')] }, fs.length ? h('ul.lista', fs.slice(0, 8).map(f => h('li', f.t === 'equipe' ? logo(f.id) : foto(f.id, f.nome), h('a', { href: `#/${f.t}/${f.id}` }, f.nome)))) : vazio('Nenhum favorito ainda.', h('a.bt', { href: '#/painel' }, 'Escolher favoritos'))),
      bloco('Estado das coletas', { acoes: [h('a.bt.n', { href: '#/tarefas' }, 'Tarefas e dados')] }, !tf.ligadas && h('p.aviso', 'As rotinas automáticas estão pausadas.'), h('ul.lista', exec.slice(0, 5).map(t => h('li', h('span', t.nome), h('span.esp', { class: t.ult?.estado === 'falhou' ? 'ruim' : 'fraco' }, tf.progresso.some(x => x.tarefa === t.id) ? 'Em execução' : t.ult?.estado === 'falhou' ? `Falhou. Último sucesso: ${t.ultimoSucesso ? quando(t.ultimoSucesso) : 'nenhum'}` : t.ultimoSucesso ? quando(t.ultimoSucesso) : t.ativa ? 'Ainda não rodou' : 'Pausada')))))));
}

export async function painel({ sinal: s }) {
  const fs = favs(), js = fs.filter(f => f.t === 'jogador'), es = fs.filter(f => f.t === 'equipe');
  const [t, e, ls, ns] = await Promise.all([pedir('tabela', {}, s), pedir('equipes', {}, s), docs('listas'), docs('notas')]);
  const lin = t.linhas.filter(l => js.some(f => f.id === l.pid)), pm = new Map(t.linhas.map(l => [l.pid, l]));
  const tira = (tp, id) => { salvarPref('favoritos', favs().filter(f => !(f.t === tp && f.id === id))); import('./app.js').then(m => m.render(true)); };
  const refaz = () => import('./app.js').then(m => m.render(true));
  const lista = l => { const d = l.dados; const salvar = async () => { await salvarDoc('listas', l.id, d); refaz(); };
    return bloco(d.nome, { acoes: [h('button.bt.n', { onclick: async () => { const n = await pedirTexto('Renomear lista', 'Nome da lista', d.nome); if (n) { d.nome = n; salvar().catch(falhar); } } }, 'Renomear'), h('button.bt.n.perigo', { onclick: () => apagarDoc('listas', l.id).then(refaz).catch(falhar) }, 'Apagar lista')] },
      d.atletas.length ? h('ul.lista', d.atletas.map(a => { const x = pm.get(a.id); return h('li', foto(a.id, a.nome), h('div', linkJ(a.id, a.nome), h('div.fraco', x ? `${eq(x.time).sigla}, ${x.idade} anos, ${fmt(x.v.pts)} pts, TS ${fmt(x.v.ts)}%` : 'Sem jogos neste recorte')), h('select.esp', { 'aria-label': 'Prioridade de ' + a.nome, onchange: ev => { a.nota = ev.target.value; salvarDoc('listas', l.id, d).catch(falhar); } }, ['Sem avaliação', 'Prioridade', 'Acompanhar', 'Descartar'].map(o => h('option', { selected: a.nota === o }, o))), h('button.bt.n', { 'aria-label': 'Remover ' + a.nome, onclick: () => { d.atletas = d.atletas.filter(y => y !== a); salvar().catch(falhar); } }, '✕')); })) : h('p.nota', 'Lista vazia. Busque um atleta abaixo.'),
      selAtleta(a => { if (!d.atletas.some(y => y.id === a.id)) { d.atletas.push({ id: a.id, nome: a.nome }); salvar().catch(falhar); } }, { ph: 'Adicionar atleta', limpar: true })); };
  const por1 = (t, id, nome) => { if (!favs().some(f => f.t === t && f.id === id)) salvarPref('favoritos', [...favs(), { t, id, nome }]); avisar(nome + ' entrou nos favoritos.'); refaz(); };
  return h('div.pag', h('h1', 'Meu painel'),
    h('div.linha.fim', campo('Acompanhar atleta', selAtleta(a => por1('jogador', a.id, a.nome), { ph: 'Buscar atleta', aria: 'Acompanhar atleta', limpar: true })), campo('Acompanhar equipe', selTime(0, v => { if (v) por1('equipe', v, eq(v).nome); }, 'Escolher equipe'))),
    es.length ? bloco('Equipes favoritas', h('div.g3', es.map(f => { const x = e.find(y => y.time === f.id); return h('div', h('div.linha', logo(f.id, 'm'), h('a', { href: '#/equipe/' + f.id }, f.nome), h('button.bt.n.esp', { 'aria-label': 'Remover ' + f.nome, onclick: () => tira('equipe', f.id) }, '✕')), x && nums([['v', x.v.v], ['d', x.v.d], ['net', x.v.net]])); }))) : null,
    bloco('Atletas favoritos', js.length ? tabela({ id: 'favs', linhas: lin, ir: l => '#/jogador/' + l.pid, colunas: [{ k: 'nome', r: 'Atleta', t: (v, l) => h('span.nome', foto(l.pid, l.nome), linkJ(l.pid, l.nome)) }, { k: 'time', r: 'Equipe', v: l => eq(l.time).sigla, t: (v, l) => linkT(l.time) }, ...['j', 'min', 'pts', 'reb', 'ast', 'ts', 'usg', 'net', 'gs'].map(k => ({ k }))], vazio: 'Nenhum favorito atuou neste recorte.' }) : vazio('Busque um atleta acima para acompanhar os números dele aqui.')),
    h('div.linha', h('h2', 'Listas de observação'), h('button.bt', { onclick: async () => { const n = await pedirTexto('Nova lista', 'Nome da lista', '', 'Criar lista'); if (n) { await salvarDoc('listas', novoId(), { nome: n, atletas: [] }).catch(falhar); refaz(); } } }, 'Criar lista')),
    ls.length ? h('div.g2', ls.map(lista)) : h('p.nota', 'Crie uma lista para acompanhar um grupo de atletas, como agentes livres ou alvos de troca.'),
    ns.length ? bloco('Anotações recentes', h('ul.lista', ns.filter(n => n.dados.texto).slice(0, 12).map(n => h('li', h('a', { href: '#/' + n.dados.alvo }, n.dados.titulo), h('span.fraco', n.dados.texto.slice(0, 120)))))) : null);
}
