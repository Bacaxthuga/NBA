#!/usr/bin/env python3
"""Reúne as licenças das dependências em LICENCAS.txt.  Uso: python recursos/licencas.py <raiz> <saida> [Runtime]"""
import sys, re
from pathlib import Path
r, s = Path(sys.argv[1]), Path(sys.argv[2]); out = ['Quadra NBA: licenças de terceiros', '', 'Dados: sportsdataverse-data (https://github.com/sportsdataverse/sportsdataverse-data), com origem nas páginas públicas da NBA. Nomes, marcas e logos pertencem à NBA e às equipes; o aplicativo não é afiliado à NBA. Logos e fotos são lidos da NBA quando há internet e não acompanham os pacotes.', '']
mods = [l.split() for l in (r / 'vendor/modules.txt').read_text().splitlines() if l.startswith('# ')]
for m in mods:
    fs = [f for f in sorted((r / 'vendor' / m[1]).glob('*')) if re.match(r'(?i)(licen[cs]e|copying|notice|patents)', f.name)]
    for f in fs: out += ['=' * 78, f'{m[1]} {m[2]} ({f.name})', '=' * 78, f.read_text(errors='replace'), '']
    if not fs: out += ['=' * 78, f'{m[1]} {m[2]}: consulte https://{m[1]}', '=' * 78, '']
for n, f in (('Fonte Archivo (SIL Open Font License)', next((r / 'ui/web/fontes').glob('*OFL*'), None) or next((r / 'ui/web/fontes').glob('*[Ll][Ii][Cc]*'), None)), ('Pyodide (Mozilla Public License 2.0) e CPython', next((r / 'ui/web/pyodide').glob('*[Ll][Ii][Cc]*'), None))):
    out += ['=' * 78, n, '=' * 78, f.read_text(errors='replace') if f else 'https://github.com/pyodide/pyodide', '']
if len(sys.argv) > 3:
    rt = Path(sys.argv[3]) / 'python'
    for n, f in (('Python portátil', rt / 'LICENSE.txt'), ('DuckDB (MIT)', next(rt.glob('Lib/site-packages/duckdb*/licenses/LICENSE'), None))): out += ['=' * 78, n, '=' * 78, f.read_text(errors='replace') if f and f.exists() else 'https://duckdb.org', '']
s.write_text('\n'.join(out), encoding='utf-8-sig', newline='\r\n')
