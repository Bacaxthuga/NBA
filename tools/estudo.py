#!/usr/bin/env python3
"""Estudo histórico de previsão de jogos, feito fora do aplicativo.  Uso: python tools/estudo.py <Dados> <saida.json> [url_da_api]
Treino até 2022–23, validação em 2023–24 e 2024–25, teste em 2025–26. Todo atributo usa só jogos de dias anteriores."""
import sys, json, math, collections, warnings
import numpy as np, pandas as pd, duckdb
warnings.filterwarnings('ignore'); np.random.seed(7)
D, SAIDA = sys.argv[1], sys.argv[2]; API = sys.argv[3] if len(sys.argv) > 3 else None
INI, VAL, TES = 2001, (2023, 2024), 2025
q = duckdb.sql(f"""with t as (select a.jogo, a.time, sum(fga) fga, sum(fg3a) f3a, sum(fg3m) f3, sum(fgm) fgm, sum(fta) fta, sum(orb) orb, sum(drb) drb, sum(tov) tov, sum(pts) pts
 from read_parquet('{D}/*/atuacoes.parquet', union_by_name=true) a group by 1,2)
 select j.id, j.fase, j.data, j.casa, j.fora, j.pc, j.pf, j.pror, c.* exclude(jogo,time), f.fga ffga, f.f3a ff3a, f.f3 ff3, f.fgm ffgm, f.fta ffta, f.orb forb, f.drb fdrb, f.tov ftov
 from read_parquet('{D}/*/jogos.parquet', union_by_name=true) j join t c on c.jogo=j.id and c.time=j.casa join t f on f.jogo=j.id and f.time=j.fora where j.final order by j.data, j.id""").df().drop_duplicates('id')
q['ano'] = q.id.str[3:5].astype(int).map(lambda y: 1900 + y if y > 90 else 2000 + y); q = q[(q.ano >= INI) & (q.ano <= TES)].reset_index(drop=True)
q['dia'] = pd.to_datetime(q.data).map(lambda d: d.toordinal())
K = ['ort', 'drt', 'pace', 'efg', 'oefg', 'tovp', 'orbp', 'f3', 'ftr']; MED = dict(ort=108., drt=108., pace=95., efg=.5, oefg=.5, tovp=.13, orbp=.25, f3=.25, ftr=.25)
est = {}; elo = collections.defaultdict(lambda: 1500.); X, S, extra = [], [], []; LS = 12; temp = {}
kal = collections.defaultdict(lambda: [0., 0., 30., 30.]); holt = collections.defaultdict(lambda: [0., 0.])   # ataque, defesa, variâncias; nível e tendência
liga = dict(MED); ls = 110.; HCA = 2.5; fila = []
def novo(t, a):
    e = est.get(t)
    if e is None: e = est[t] = dict(m={h: dict(MED) for h in (8, 25)}, seq=[], ano=a, v=0, j=0, ult=None, dias=[])
    if e['ano'] != a:   # entre temporadas, um terço volta à média
        for h in e['m']:
            for k in K: e['m'][h][k] = .67 * e['m'][h][k] + .33 * liga[k]
        e.update(ano=a, v=0, j=0, dias=[], ult=None); elo[t] = 1500 + .7 * (elo[t] - 1500); x = kal[t]; x[0] *= .7; x[1] *= .7; x[2] += 9; x[3] += 9; holt[t] = [holt[t][0] * .7, 0.]
    return e
def aplica(r):
    global ls
    p = .5 * ((r.fga + .44 * r.fta - r.orb + r.tov) + (r.ffga + .44 * r.ffta - r.forb + r.ftov)); mm = r.pc - r.pf; reg = 48 / (48 + 5 * r.pror)
    v = lambda pts, op, fga, f3, fgm, fta, orb, tov, odrb, oefg: dict(ort=100 * pts / p, drt=100 * op / p, pace=p * reg, efg=(fgm + .5 * f3) / fga, oefg=oefg, tovp=tov / p, orbp=orb / max(1, orb + odrb), f3=f3 / fga * 1., ftr=fta / fga)
    ec, ef = (r.fgm + .5 * r.f3) / r.fga, (r.ffgm + .5 * r.ff3) / r.ffga; A = v(r.pc, r.pf, r.fga, r.f3, r.fgm, r.fta, r.orb, r.tov, r.fdrb, ef); B = v(r.pf, r.pc, r.ffga, r.ff3, r.ffgm, r.ffta, r.forb, r.ftov, r.drb, ec)
    c, f = est[r.casa], est[r.fora]; nc, nf = c['m'][25]['ort'] - c['m'][25]['drt'], f['m'][25]['ort'] - f['m'][25]['drt']; ec0, ef0 = elo[r.casa], elo[r.fora]
    for e, o, z, n_op, casa in ((c, f, A, nf, 1), (f, c, B, nc, 0)):
        aj = dict(z); aj['ort'] += o['_d'] ; aj['drt'] += o['_o']   # ajuste ao adversário, com a força dele antes do jogo
        e['seq'].append([(z['ort'] - z['drt']) / 12, n_op / 6, casa - .5, (z['ort'] - liga['ort']) / 12, (z['drt'] - liga['drt']) / 12, (z['efg'] - .5) * 12, min(7, r.dia - (e['ult'] or r.dia - 7)) / 7]); e['seq'] = e['seq'][-LS:]
        for h in e['m']:
            a = 1 - .5 ** (1 / h)
            for k in K: e['m'][h][k] += a * (aj[k] - e['m'][h][k])
    for k in K: liga[k] += .001 * (A[k] - liga[k]) + .001 * (B[k] - liga[k])
    d = ec0 - ef0 + 70; pr = 1 / (1 + 10 ** (-d / 400)); mult = math.log(abs(mm) + 1) * 2.2 / (abs(d) * .001 * (1 if (d > 0) == (mm > 0) else -1) + 2.2); g = 18 * mult * ((mm > 0) - pr); elo[r.casa] += g; elo[r.fora] -= g
    for e, x in ((c, mm > 0), (f, mm < 0)): e['v'] += x; e['j'] += 1; e['ult'] = r.dia; e['dias'].append(r.dia)
    a, b = kal[r.casa], kal[r.fora]; R = 125.   # hierárquico: ataque e defesa de cada equipe vêm de uma distribuição comum
    for of, de, y in ((a, b, r.pc * reg - ls - HCA / 2), (b, a, r.pf * reg - ls + HCA / 2)):
        V = of[2] + de[3] + R; er = y - (of[0] + de[1]); k1, k2 = of[2] / V, de[3] / V; of[0] += k1 * er; de[1] += k2 * er; of[2] *= 1 - k1; de[3] *= 1 - k2
    for z in (a, b): z[2] += .12; z[3] += .12
    ls += .004 * ((r.pc + r.pf) / 2 * reg - ls)
    for t, m, o in ((r.casa, mm - HCA, r.fora), (r.fora, -mm + HCA, r.casa)):
        pass
    hc, hf = holt[r.casa][0], holt[r.fora][0]
    for t, m in ((r.casa, mm - HCA + hf), (r.fora, -mm + HCA + hc)): n, b_ = holt[t]; nn = .07 * m + .93 * (n + b_); holt[t] = [nn, .02 * (nn - n) + .9 * b_]
dia = None; info = []
for r in q.itertuples():
    if dia is not None and r.dia != dia:
        for z in fila: aplica(z)
        fila = []
    dia = r.dia; c, f = novo(r.casa, r.ano), novo(r.fora, r.ano); fila.append(r)
    for e in (c, f): e['_o'] = liga['ort'] - e['m'][25]['ort']; e['_d'] = liga['drt'] - e['m'][25]['drt']
    ds = lambda e: (min(7, r.dia - e['ult']) if e['ult'] else 7); n4 = lambda e: sum(r.dia - x <= 4 for x in e['dias'][-4:]); wp = lambda e: (e['v'] + 4) / (e['j'] + 8)
    X.append([elo[r.casa] - elo[r.fora], ds(c), ds(f), ds(c) == 1, ds(f) == 1, n4(c), n4(f), wp(c), wp(f), min(c['j'], 82), r.fase == 'PO', *[c['m'][h][k] - f['m'][h][k] for h in (8, 25) for k in K], c['m'][25]['ort'] - f['m'][25]['drt'], f['m'][25]['ort'] - c['m'][25]['drt']])
    pad = lambda s: [[0.] * 7] * (LS - len(s)) + s; S.append([pad(c['seq']), pad(f['seq'])]); a, b = kal[r.casa], kal[r.fora]; info.append([a[0] + b[1] - b[0] - a[1] + HCA, holt[r.casa][0] + holt[r.casa][1] - holt[r.fora][0] - holt[r.fora][1] + HCA])
X, S, info = np.array(X, float), np.array(S, np.float32), np.array(info); y = (q.pc - q.pf).values.astype(float); w = y > 0; A = q.ano.values
tr, va, te = (A >= INI + 2) & (A < VAL[0]), np.isin(A, VAL), A == TES; print('jogos', tr.sum(), va.sum(), te.sum(), flush=True)
from sklearn.linear_model import LogisticRegression, PoissonRegressor
from sklearn.preprocessing import StandardScaler, OneHotEncoder
from sklearn.ensemble import RandomForestRegressor, ExtraTreesRegressor
from scipy.optimize import minimize
sc = StandardScaler().fit(X[tr]); Z = sc.transform(X).astype(np.float32); P = {}; nj = 4
P['Referência simples: mando e campanha'] = LogisticRegression().fit(np.c_[X[tr, 7] - X[tr, 8]], w[tr]).decision_function(np.c_[X[:, 7] - X[:, 8]]) * 6
P['Bayesiano hierárquico dinâmico'] = info[:, 0]; P['Séries exponenciais (Holt)'] = info[:, 1]
pc = PoissonRegressor(alpha=.01, max_iter=400).fit(Z[tr], q.pc.values[tr]); pf = PoissonRegressor(alpha=.01, max_iter=400).fit(Z[tr], q.pf.values[tr]); P['Poisson (pontos de cada equipe)'] = pc.predict(Z) - pf.predict(Z)
P['Random Forest'] = RandomForestRegressor(400, min_samples_leaf=25, max_features=.35, n_jobs=nj, random_state=7).fit(X[tr], y[tr]).predict(X)
P['Extra Trees'] = ExtraTreesRegressor(400, min_samples_leaf=15, max_features=.6, n_jobs=nj, random_state=7).fit(X[tr], y[tr]).predict(X); print('árvores', flush=True)
import xgboost, lightgbm, catboost
P['XGBoost'] = xgboost.XGBRegressor(n_estimators=350, learning_rate=.025, max_depth=3, subsample=.7, colsample_bytree=.5, min_child_weight=40, reg_lambda=10, n_jobs=nj, random_state=7).fit(X[tr], y[tr]).predict(X)
P['LightGBM'] = lightgbm.LGBMRegressor(n_estimators=350, learning_rate=.025, num_leaves=8, min_child_samples=80, subsample=.7, subsample_freq=1, colsample_bytree=.5, reg_lambda=10, n_jobs=nj, verbose=-1, random_state=7).fit(X[tr], y[tr]).predict(X)
P['CatBoost'] = catboost.CatBoostRegressor(iterations=500, learning_rate=.03, depth=4, l2_leaf_reg=10, verbose=0, thread_count=nj, random_seed=7).fit(X[tr], y[tr]).predict(X); print('impulso', flush=True)
import jax, jax.numpy as jnp
def adam(ini, frente, ep, lr, wd, bs=512, ns=2):
    out = 0
    for s in range(ns):
        k = jax.random.PRNGKey(s); par = ini(k); m = jax.tree.map(jnp.zeros_like, par); v = m; idx = np.where(tr)[0]; T = 0; rg = np.random.default_rng(s); tot = ep * (len(idx) // bs)
        def perda(p, z, sq, yy): return jnp.mean((frente(p, z, sq) - yy) ** 2)
        @jax.jit
        def passo(p, m, v, t, z, sq, yy):
            g = jax.grad(perda)(p, z, sq, yy); l = lr * .5 * (1 + jnp.cos(jnp.pi * t / tot)); m = jax.tree.map(lambda a, b: .9 * a + .1 * b, m, g); v = jax.tree.map(lambda a, b: .999 * a + .001 * b * b, v, g)
            return jax.tree.map(lambda a, b, c: a - l * (b / (1 - .9 ** t) / (jnp.sqrt(c / (1 - .999 ** t)) + 1e-8) + wd * a), p, m, v), m, v
        for _ in range(ep):
            rg.shuffle(idx)
            for i in range(0, len(idx) - bs + 1, bs): j = idx[i:i + bs]; T += 1; par, m, v = passo(par, m, v, T, Z[j], S[j], y[j] / 13)
        out = out + np.concatenate([np.array(frente(par, Z[i:i + 4096], S[i:i + 4096])) for i in range(0, len(Z), 4096)]) * 13
    return out / ns
nx, ns_, H = Z.shape[1], S.shape[-1], 24; W = lambda k, a, b: jax.random.normal(k, (a, b)) * math.sqrt(1 / a); ks = lambda k, n: jax.random.split(k, n)
def cab(k, a): x = ks(k, 2); return dict(a=W(x[0], a, 32), b=jnp.zeros(32), c=W(x[1], 32, 1) * .1, d=jnp.zeros(1))
def cabf(p, z): return ((jax.nn.gelu(z @ p['a'] + p['b'])) @ p['c'] + p['d'])[:, 0]
P['Rede neural densa'] = adam(lambda k: cab(k, nx), lambda p, z, s: cabf(p, z), 14, 2e-3, 2e-2)
def ini_rnn(g):
    def f(k): x = ks(k, 3); return dict(u=W(x[0], ns_ + H, g * H), b=jnp.zeros(g * H), h=cab(x[1], 2 * H + 5))
    return f
def seqf(cel):
    def f(p, z, s):
        def r(t): return cel(p, jnp.swapaxes(t, 0, 1))
        return cabf(p['h'], jnp.concatenate([r(s[:, 0]), r(s[:, 1]), z[:, 1:5], z[:, 10:11]], 1))   # sequências mais descanso; sem as médias prontas
    return f
def rnn(p, t): return jax.lax.scan(lambda h, x: (jnp.tanh(jnp.concatenate([x, h], 1) @ p['u'] + p['b']), 0), jnp.zeros((t.shape[1], H)), t)[0]
def lstm(p, t):
    def c(e, x): h, m = e; a, b, d, n = jnp.split(jnp.concatenate([x, h], 1) @ p['u'] + p['b'], 4, 1); m = jax.nn.sigmoid(a + 1) * m + jax.nn.sigmoid(b) * jnp.tanh(n); return (jax.nn.sigmoid(d) * jnp.tanh(m), m), 0
    z = jnp.zeros((t.shape[1], H)); return jax.lax.scan(c, (z, z), t)[0][0]
P['RNN'] = adam(ini_rnn(1), seqf(rnn), 8, 2e-3, 1e-2); P['LSTM'] = adam(ini_rnn(4), seqf(lstm), 8, 3e-3, 1e-2); print('sequências', flush=True)
def ini_tr(k): x = ks(k, 9); return dict(e=W(x[0], ns_, H), pos=jax.random.normal(x[1], (LS, H)) * .05, q=W(x[2], H, H), k=W(x[3], H, H), v=W(x[4], H, H), o=W(x[5], H, H), f=W(x[6], H, 48), g=W(x[7], 48, H), h=cab(x[8], 2 * H + 5))
def norm(x): return (x - x.mean(-1, keepdims=True)) / (x.std(-1, keepdims=True) + 1e-5)
def trans(p, t):
    x = jnp.swapaxes(t, 0, 1) @ p['e'] + p['pos']; sep = lambda y: y.reshape(*y.shape[:2], 2, H // 2).swapaxes(1, 2); n = norm(x); a = jax.nn.softmax(sep(n @ p['q']) @ sep(n @ p['k']).swapaxes(2, 3) / math.sqrt(H // 2)) @ sep(n @ p['v']); x = x + a.swapaxes(1, 2).reshape(x.shape) @ p['o']; return (x + jax.nn.gelu(norm(x) @ p['f']) @ p['g']).mean(1)
P['Transformer'] = adam(ini_tr, seqf(trans), 8, 2e-3, 1e-2)
C = {}; ult = tr & (A >= VAL[0] - 6)
for n, m in P.items(): C[n] = LogisticRegression(C=1e3).fit(m[va][:, None], w[va]).predict_proba(m[:, None])[:, 1]   # margem vira chance com dois parâmetros, ajustados na validação
E = [n for n in P if not n.startswith('Ref')]; L = np.array([np.log(C[n] / (1 - C[n])) for n in E]); ll = lambda p, m: -np.mean(np.where(w[m], np.log(p[m]), np.log(1 - p[m])))
def obj(t): g = np.exp(t - t.max()); g /= g.sum(); return ll(1 / (1 + np.exp(-g @ L)), va) + .002 * np.sum(g * g)
t = minimize(obj, np.zeros(len(E)), method='L-BFGS-B').x; g = np.exp(t - t.max()); g /= g.sum(); C['Combinação ponderada'] = 1 / (1 + np.exp(-g @ L)); P['Combinação ponderada'] = sum(a * P[n] for a, n in zip(g, E))
def med(m): return sorted([dict(nome=n, brier=round(float(np.mean((C[n][m] - w[m]) ** 2)), 4), logloss=round(float(ll(C[n], m)), 4), acerto=round(float(np.mean((C[n][m] > .5) == w[m]) * 100), 1), mae=round(float(np.mean(np.abs(P[n][m] - y[m]))), 2), n=int(m.sum())) for n in P], key=lambda z: z['logloss'])
V, T = med(va), med(te); ref = next(z for z in T if z['nome'].startswith('Ref')); esc = V[0]['nome']; te_esc = next(z for z in T if z['nome'] == esc)
dif = np.where(w[te], np.log(C[esc][te]), np.log(1 - C[esc][te])) - np.where(w[te], np.log(C[ref['nome']][te]), np.log(1 - C[ref['nome']][te])); rg = np.random.default_rng(1); bs = [dif[rg.integers(0, len(dif), len(dif))].mean() for _ in range(2000)]; lo, hi = np.percentile(bs, [2.5, 97.5])
extra = ''
if API:
    import urllib.request; d = json.load(urllib.request.urlopen(API + 'api/avaliar')); u = next(z for z in d['teste'] if z['nome'] == d['escolhido']); extra = f" No mesmo período, o modelo em uso no aplicativo ({u['nome'].lower()}) teve log loss {u['logloss']:.3f} e acerto de {u['acerto']:.1f}% em {u['n']} jogos."
import re; br = lambda s: re.sub(r'(\d)\.(\d)', r'\1,\2', s)
det = {'Referência simples: mando e campanha': 'Regressão logística com a diferença de aproveitamento encolhido e o mando.', 'Poisson (pontos de cada equipe)': 'Duas regressões de Poisson, uma para os pontos do mandante e outra para os do visitante.', 'Bayesiano hierárquico dinâmico': 'Ataque e defesa de cada equipe com distribuição comum da liga, atualizados jogo a jogo por filtro gaussiano.', 'Séries exponenciais (Holt)': 'Suavização exponencial com nível e tendência amortecida da margem ajustada ao adversário.', 'Random Forest': '400 árvores, mínimo de 25 jogos por folha.', 'Extra Trees': '400 árvores, mínimo de 15 jogos por folha.', 'XGBoost': '350 árvores de profundidade 3, taxa 0,025.', 'LightGBM': '350 árvores de 8 folhas, taxa 0,025.', 'CatBoost': '500 árvores de profundidade 4, taxa 0,03.', 'Rede neural densa': 'Uma camada de 32 unidades, média de duas sementes.', 'RNN': 'Rede recorrente simples de 24 unidades sobre os últimos 12 jogos de cada equipe, sem as médias prontas.', 'LSTM': 'LSTM de 24 unidades sobre os últimos 12 jogos de cada equipe, sem as médias prontas.', 'Transformer': 'Uma camada de atenção com duas cabeças sobre os últimos 12 jogos de cada equipe, sem as médias prontas.', 'Combinação ponderada': 'Pesos achados na validação: ' + ', '.join(f'{n} {a * 100:.0f}%' for a, n in sorted(zip(g, E), reverse=True) if a > .02) + '.'}
json.dump(dict(descricao=f'{f'{len(q):,}'.replace(',', '.')} jogos de {INI}–{(INI + 1) % 100:02d} a 2025–26, temporada regular, play-in e playoffs. Treino em {f'{int(tr.sum()):,}'.replace(',', '.')} jogos até 2022–23. A conversão de margem em chance e os pesos da combinação usam a validação; o teste não influenciou nenhuma escolha.', validacaoPeriodo='2023–24 e 2024–25', testePeriodo='2025–26', validacao=V, teste=T,
  conclusao=br(f"O melhor na validação foi {esc}. No teste ele teve log loss {te_esc['logloss']:.3f} contra {ref['logloss']:.3f} da referência simples; a vantagem por jogo ficou entre {lo:.3f} e {hi:.3f} (intervalo de 95% por reamostragem).{extra} Trocar de algoritmo mudou pouco. O ganho maior veio de acrescentar informação: o aplicativo usa um modelo linear com a produção de cada atleta e o boletim de lesões, que nenhum destes modelos recebe."),
  atributos='Elo, dias de descanso, jogos em dias seguidos e em quatro dias, aproveitamento, playoffs e médias móveis (meias-vidas de 8 e 25 jogos, ajustadas ao adversário) de ORtg, DRtg, ritmo, eFG%, eFG% sofrido, erros, rebote ofensivo, bolas de três e lances livres. Atletas e lesões não entraram neste estudo.', modelos=[dict(nome=n, det=det[n]) for n in det]), open(SAIDA, 'w'), ensure_ascii=False, indent=1)
print(pd.DataFrame(T).to_string()); print(pd.DataFrame(V)[['nome', 'logloss']].to_string()); print(esc, lo, hi)
