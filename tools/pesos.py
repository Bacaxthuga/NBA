#!/usr/bin/env python3
"""Ajusta os pesos do modelo de elenco e grava internal/motor/pesos.go.
Uso: go run ./cmd/dados -destino Dados -atributos atributos.csv -de 2002 -ate 2026 && python tools/pesos.py atributos.csv
Treino de 2012-13 a 2022-23. As temporadas seguintes só medem o resultado."""
import sys, os, numpy as np, pandas as pd
from sklearn.linear_model import Ridge
from sklearn.preprocessing import StandardScaler
from statistics import NormalDist
d = pd.read_csv(sys.argv[1], dtype={'jogo': str}); nomes = list(d.columns[3:]); X, y, a = d[nomes].values, d.dif.values.astype(float), d.ano.values
tr = (a >= 2012) & (a <= 2022); s = StandardScaler().fit(X[tr]); m = Ridge(100).fit(s.transform(X[tr]), y[tr]); w = m.coef_ / s.scale_; b = m.intercept_ - (w * s.mean_).sum()
sig = float(np.std(y[tr] - X[tr] @ w - b)); cdf = np.vectorize(NormalDist().cdf)
for t in range(2002, a.max() + 1):
    k = a == t; p = np.clip(cdf((X[k] @ w + b) / sig), .01, .99); v = y[k] > 0
    print(t, 'treino' if 2012 <= t <= 2022 else 'fora  ', k.sum(), 'log loss %.4f  Brier %.4f  acerto %.1f%%  erro %.2f' % (-np.mean(np.where(v, np.log(p), np.log(1 - p))), np.mean((p - v) ** 2), 100 * np.mean((p > .5) == v), np.mean(abs(X[k] @ w + b - y[k]))))
print(dict(zip(nomes, w.round(3))), 'mando %.2f sigma %.2f' % (b, sig))
if '--so-medir' not in sys.argv:
    open(os.path.join(os.path.dirname(__file__), '../internal/motor/pesos.go'), 'w').write(f'''package motor

type pesosModelo struct {{
	Treino       string
	Mando, Sigma float64
	X            []float64
}}

// Gerado por tools/pesos.py. A ordem é a de NomesAtrib.
var pesos = pesosModelo{{
	Treino: "{tr.sum()} jogos de 2012–13 a 2022–23",
	Mando:  {b:.6g},
	Sigma:  {sig:.6g},
	X:      []float64{{{', '.join(f'{x:.6g}' for x in w)}}},
}}
''')
