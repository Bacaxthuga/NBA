#!/usr/bin/env python3
"""Gera o APK do Quadra NBA, ou só o arquivo de temporadas do iPhone.
Uso: python recursos/android.py [--so-temporadas] [--abi arm64-v8a,x86_64] [--desde 1996] [--depurar] [--saida nome.apk]
Precisa de: Go, JDK 17 ou posterior, Android SDK (build-tools 36, platform 36) em ANDROID_SDK e NDK em ANDROID_NDK.
A chave de assinatura fica fora do código: QUADRA_CHAVE (arquivo .p12) e QUADRA_CHAVE_SENHA. Uma atualização só instala por cima se usar a mesma chave."""
import argparse, os, re, shutil, subprocess, sys, tempfile, zipfile
from pathlib import Path
R = Path(__file__).resolve().parent.parent; A = R / 'android'; S = R / 'saida'; S.mkdir(exist_ok=True)
V = re.search(r'Versao = "([\d.]+)"', (R / 'cmd/quadra/main.go').read_text(encoding='utf-8'))[1]
p = argparse.ArgumentParser(); p.add_argument('--abi', default='arm64-v8a'); p.add_argument('--desde', type=int, default=1996); p.add_argument('--depurar', action='store_true'); p.add_argument('--so-temporadas', action='store_true'); p.add_argument('--saida', default=f'QuadraNBA_{V}_Android.apk'); o = p.parse_args()

def temporadas(z, prefixo):  # sem compressão: o motor lê as temporadas direto do pacote
    n = 0
    for d in sorted((R / 'Dados').iterdir()):
        if d.name.isdigit():  # das que ficam de fora vão os resumos: carreiras, recordes, draft e campeões seguem completos
            for f in sorted(d.glob('*')):
                if f.suffix in ('.parquet', '.json') and (int(d.name) >= o.desde or f.stem in ('resumo', 'draft', 'jogos', 'equipes')): z.write(f, f'{prefixo}{d.name}/{f.name}', zipfile.ZIP_STORED); n += 1
    print(n, 'arquivos de temporadas')
if o.so_temporadas:  # para o aplicativo do iPhone (ios/montar.sh)
    with zipfile.ZipFile(S / 'temporadas.zip', 'w') as z: temporadas(z, '')
    sys.exit()
SDK, NDK = Path(os.environ['ANDROID_SDK']), Path(os.environ['ANDROID_NDK']); BT = SDK / 'build-tools/36.0.0'; JAR = SDK / 'platforms/android-36/android.jar'
MIN = 29; COD = sum(int(x) * m for x, m in zip(V.split('.'), (10000, 100, 1)))
ARQ = {'arm64-v8a': ('arm64', 'aarch64'), 'x86_64': ('amd64', 'x86_64')}
run = lambda *a, **k: subprocess.run([str(x) for x in a], check=True, **k)

# GO_SOBREPOR: arquivo -overlay do Go, usado só nos testes com o simulador x86_64
SOBRE = ['-overlay', os.environ['GO_SOBREPOR']] if os.environ.get('GO_SOBREPOR') else []
def nativo(abi, dest):
    go, tri = ARQ[abi]; cc = NDK / f'toolchains/llvm/prebuilt/linux-x86_64/bin/{tri}-linux-android{MIN}-clang'
    dest.parent.mkdir(parents=True, exist_ok=True)
    # No Android, o Go devolve memória só quando o sistema pede; madvdontneed=1 devolve na hora, como no Linux.
    run('go', 'build', '-mod=vendor', '-buildvcs=false', '-trimpath', '-buildmode=c-shared', *SOBRE, '-ldflags', f'-s -w -X main.Versao={V} -X runtime.godebugDefault=madvdontneed=1 -extldflags=-Wl,-z,max-page-size=16384,-soname,libquadra.so', '-o', dest, './cmd/movel',
        cwd=R, env={**os.environ, 'GOOS': 'android', 'GOARCH': go, 'CGO_ENABLED': '1', 'CC': str(cc)}); dest.with_suffix('.h').unlink(missing_ok=True); print(abi, dest.stat().st_size // 2**20, 'MB')

with tempfile.TemporaryDirectory() as t:
    t = Path(t); (t / 'dex').mkdir(); (t / 'cls').mkdir(); (t / 'gen').mkdir()
    man = (A / 'AndroidManifest.xml').read_text(encoding='utf-8')
    if o.depurar: man = man.replace('<application ', '<application android:debuggable="true" ')
    (t / 'AndroidManifest.xml').write_text(man, encoding='utf-8')
    run(BT / 'aapt2', 'compile', '--dir', A / 'res', '-o', t / 'res.zip')
    run(BT / 'aapt2', 'link', '-o', t / 'base.apk', '-I', JAR, '--manifest', t / 'AndroidManifest.xml', '--java', t / 'gen', '--min-sdk-version', MIN, '--target-sdk-version', 35, '--version-code', COD, '--version-name', V, t / 'res.zip')
    run('javac', '-encoding', 'UTF-8', '-Xlint:-options', '-nowarn', '--release', '11', '-cp', JAR, '-d', t / 'cls', *(A / 'java').rglob('*.java'), *(t / 'gen').rglob('*.java'))
    run(BT / 'd8', '--release', '--min-api', MIN, '--lib', JAR, '--output', t / 'dex', *(t / 'cls').rglob('*.class'))
    abis = o.abi.split(',')
    for a in abis: nativo(a, t / f'lib/{a}/libquadra.so')
    with zipfile.ZipFile(t / 'base.apk', 'a') as z:
        z.write(t / 'dex/classes.dex', 'classes.dex', zipfile.ZIP_DEFLATED)
        for a in abis: z.write(t / f'lib/{a}/libquadra.so', f'lib/{a}/libquadra.so', zipfile.ZIP_STORED)
        temporadas(z, 'assets/dados/')
    run(BT / 'zipalign', '-f', '-P', '16', '4', t / 'base.apk', t / 'alinhado.apk')
    k, s = os.environ.get('QUADRA_CHAVE'), os.environ.get('QUADRA_CHAVE_SENHA')
    if not k or not s: sys.exit('Defina QUADRA_CHAVE e QUADRA_CHAVE_SENHA para assinar o APK.')
    run(BT / 'apksigner', 'sign', '--ks', k, '--ks-type', 'PKCS12', '--ks-pass', 'env:QUADRA_CHAVE_SENHA', '--min-sdk-version', MIN, '--v2-signing-enabled', 'true', '--v4-signing-enabled', 'false', '--out', S / o.saida, t / 'alinhado.apk')
run(BT / 'apksigner', 'verify', '--min-sdk-version', MIN, S / o.saida); print(o.saida, (S / o.saida).stat().st_size // 2**20, 'MB', 'versionCode', COD)
