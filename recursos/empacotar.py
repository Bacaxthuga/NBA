#!/usr/bin/env python3
"""Gera os arquivos de entrega em saida/.  Uso: python recursos/empacotar.py [exe|runtime|portatil|instalador|fonte|atualizacao <versao_minima>] ...
Precisa de Go 1.27.4 ou posterior. "runtime" baixa Python e DuckDB das fontes oficiais; "instalador" usa o makensis (NSIS 3)."""
import hashlib, io, json, os, re, shutil, subprocess, sys, urllib.request, zipfile
from pathlib import Path
R = Path(__file__).resolve().parent.parent; S = R / 'saida'; S.mkdir(exist_ok=True)
V = re.search(r'Versao = "([\d.]+)"', (R / 'cmd/quadra/main.go').read_text(encoding='utf-8'))[1]; P = S / 'QuadraNBA'
PY, DUCK = '3.13.17', '2.0.1'
def exe():
    subprocess.run(['go', 'build', '-mod=vendor', '-buildvcs=false', '-trimpath', '-ldflags', f'-H windowsgui -s -w -X main.Versao={V}', '-o', str(S / 'QuadraNBA.exe'), './cmd/quadra'], cwd=R, check=True, env={**os.environ, 'GOOS': 'windows', 'GOARCH': 'amd64', 'CGO_ENABLED': '0'}); assinar(S / 'QuadraNBA.exe'); print('exe', (S / 'QuadraNBA.exe').stat().st_size)
def assinar(*arqs):
    """Assinatura digital opcional. QUADRA_ASSINAR traz o comando, com {arquivo} no lugar do caminho; sem ela, nada é assinado."""
    c = os.environ.get('QUADRA_ASSINAR')
    for a in arqs if c else ():
        if '{arquivo}' not in c: sys.exit('QUADRA_ASSINAR precisa conter {arquivo}.')
        if subprocess.run(c.replace('{arquivo}', f'"{a}"'), shell=True).returncode: sys.exit(f'A assinatura de {Path(a).name} falhou.')
        print('assinado', Path(a).name)
def baixar(u): return urllib.request.urlopen(u, timeout=120).read()
def runtime():
    d = R / 'Runtime/python'; shutil.rmtree(d, ignore_errors=True); d.mkdir(parents=True); z = zipfile.ZipFile(io.BytesIO(baixar(f'https://api.nuget.org/v3-flatcontainer/python/{PY}/python.{PY}.nupkg')))
    fora = ('tools/include/', 'tools/libs/', 'tools/Scripts/', 'tools/Lib/ensurepip/', 'tools/Lib/idlelib/', 'tools/Lib/tkinter/', 'tools/Lib/turtledemo/', 'tools/Lib/test/', 'tools/Lib/site-packages/', 'tools/Lib/lib2to3/')
    for n in z.namelist():
        if n.startswith('tools/') and not n.startswith(fora) and not n.endswith('/') and '__pycache__' not in n: a = d / n[6:]; a.parent.mkdir(parents=True, exist_ok=True); a.write_bytes(z.read(n))
    j = json.loads(baixar(f'https://pypi.org/pypi/duckdb/{DUCK}/json')); w = next(x for x in j['urls'] if x['filename'].endswith('cp312-abi3-win_amd64.whl')); b = baixar(w['url']); assert hashlib.sha256(b).hexdigest() == w['digests']['sha256'], 'DuckDB com soma diferente'
    zipfile.ZipFile(io.BytesIO(b)).extractall(d / 'Lib/site-packages'); (R / 'Runtime/VERSOES.txt').write_text(f'Python {PY} (api.nuget.org/python)\r\nDuckDB {DUCK} (pypi.org/duckdb)\r\n', encoding='utf-8'); print('runtime', sum(f.stat().st_size for f in d.rglob('*') if f.is_file()) // 2**20, 'MB')
def pasta():
    shutil.rmtree(P, ignore_errors=True); P.mkdir(); shutil.copy(S / 'QuadraNBA.exe', P); shutil.copy(R / 'LEIA-ME.txt', P)
    shutil.copytree(R / 'Runtime', P / 'Runtime', ignore=shutil.ignore_patterns('__pycache__')); shutil.copytree(R / 'Dados', P / 'Dados', ignore=shutil.ignore_patterns('*.anterior', '*.novo', 'bruto')); subprocess.run([sys.executable, str(R / 'recursos/licencas.py'), str(R), str(P / 'LICENCAS.txt'), str(P / 'Runtime')], check=True)
def zipar(d, saida, raiz):
    with zipfile.ZipFile(saida, 'w', zipfile.ZIP_DEFLATED, compresslevel=6) as z:
        for f in sorted(d.rglob('*')):
            if f.is_file(): z.write(f, Path(raiz) / f.relative_to(d), compress_type=zipfile.ZIP_STORED if f.suffix == '.parquet' else None)
    assert zipfile.ZipFile(saida).testzip() is None; print(saida.name, saida.stat().st_size // 2**20, 'MB')
def portatil(): pasta(); zipar(P, S / f'QuadraNBA_{V}_Windows_x64.zip', 'QuadraNBA')
def complemento():
    """Só o que mudou em Dados desde a versão mínima. O programa encaixa na primeira abertura; o instalador e a atualização levam."""
    ant = os.environ.get('QUADRA_DADOS_ANTERIORES')
    if ant: subprocess.run(['go', 'run', './cmd/dados', '-destino', str(R / 'Dados'), '-anterior', ant, '-complemento', str(P / 'Complemento/dados.zip')], cwd=R, check=True)
    return bool(ant)
def instalador():
    if not P.exists(): pasta()
    complemento()
    x = '/' if os.name == 'nt' else '-'
    subprocess.run(['makensis', x + 'V2', x + 'INPUTCHARSET', 'UTF8', f'{x}DVERSAO={V}', f'{x}DPASTA={P}', f'{x}DRECURSOS={R / "recursos"}', *([f"{x}DASSINAR={os.environ['QUADRA_ASSINAR'].replace('{arquivo}', '%1')}"] if os.environ.get('QUADRA_ASSINAR') else []), f'{x}DSAIDA={S / f"QuadraNBA_{V}_Instalador.exe"}', str(R / 'recursos/instalador.nsi')], check=True); shutil.rmtree(P / 'Complemento', ignore_errors=True); assinar(S / f'QuadraNBA_{V}_Instalador.exe'); print('instalador', (S / f'QuadraNBA_{V}_Instalador.exe').stat().st_size // 2**20, 'MB')
def fonte():
    a = S / 'fonte'; shutil.rmtree(a, ignore_errors=True); shutil.copytree(R, a, ignore=lambda d, n: [x for x in n if x in ('.git', 'saida', '__pycache__', 'catboost_info') or (Path(d) == R and x in ('Dados', 'Runtime'))])
    subprocess.run([sys.executable, str(R / 'recursos/licencas.py'), str(R), str(a / 'LICENCAS.txt')], check=True); zipar(a, S / f'QuadraNBA_{V}_Codigo_Fonte.zip', f'QuadraNBA_{V}_Codigo_Fonte'); shutil.rmtree(a)
def atualizacao(minima):
    """Pacote incremental: executável, textos e as tabelas novas de Dados, que o programa encaixa na primeira abertura. Runtime fica como está."""
    pasta() if not P.exists() else None; fs = ['QuadraNBA.exe', 'LEIA-ME.txt', 'LICENCAS.txt']
    if complemento(): fs.append('Complemento/dados.zip')
    m = dict(produto='Quadra NBA', versao=V, minima=minima, arquivos={n: hashlib.sha256((P / n).read_bytes()).hexdigest() for n in fs}); a = S / f'QuadraNBA_{V}_Atualizacao.zip'
    with zipfile.ZipFile(a, 'w', zipfile.ZIP_DEFLATED) as z: z.writestr('atualizacao.json', json.dumps(m, indent=1)); [z.write(P / n, n) for n in fs]
    shutil.rmtree(P / 'Complemento', ignore_errors=True); assert zipfile.ZipFile(a).testzip() is None; print(a.name, a.stat().st_size // 2**20, 'MB')
if __name__ == '__main__':
    a = sys.argv[1:] or ['exe', 'runtime', 'portatil', 'instalador', 'fonte']
    while a: n = a.pop(0); globals()[n](a.pop(0)) if n == 'atualizacao' else globals()[n]()
