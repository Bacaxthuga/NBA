#!/bin/bash
# Monta o aplicativo do iPhone em um Mac com o Xcode, sem assinatura.
# Uso: ios/montar.sh aparelho|simulador [temporadas.zip]
#   aparelho   gera saida/QuadraNBA_<versão>_iPhone.ipa; para instalar, é preciso assinar com um Apple ID
#   simulador  gera saida/QuadraNBA.app para o iPhone simulado, em Mac com Apple Silicon ou Intel
# temporadas.zip sai de "python recursos/android.py --so-temporadas"; sem ele, o aplicativo abre sem dados.
set -euo pipefail
cd "$(dirname "$0")/.."
ALVO=${1:-aparelho}; DADOS=${2:-}
V=$(sed -nE 's/.*Versao = "([0-9.]+)".*/\1/p' cmd/quadra/main.go | head -1)
case $ALVO in
  aparelho) KIT=iphoneos; PLAT=iPhoneOS; ARQ=arm64; TRIPLA=arm64-apple-ios15.0; MIN=-miphoneos-version-min=15.0 ;;
  simulador) KIT=iphonesimulator; PLAT=iPhoneSimulator; ARQ=$(uname -m); TRIPLA=$ARQ-apple-ios15.0-simulator; MIN=-mios-simulator-version-min=15.0 ;;
  *) echo "alvo desconhecido: $ALVO"; exit 1 ;;
esac
SDK=$(xcrun --sdk $KIT --show-sdk-path); T=$(mktemp -d); APP=$T/Payload/QuadraNBA.app; mkdir -p "$APP" saida
F="-isysroot $SDK -arch $ARQ $MIN"
GOOS=ios GOARCH=${ARQ/x86_64/amd64} CGO_ENABLED=1 CC="$(xcrun --sdk $KIT -f clang)" CGO_CFLAGS="$F" CGO_LDFLAGS="$F" \
  go build -mod=vendor -buildvcs=false -trimpath -buildmode=c-archive -ldflags "-s -w -X main.Versao=$V" -o "$T/libquadra.a" ./cmd/movel
xcrun --sdk $KIT swiftc -sdk "$SDK" -target $TRIPLA -swift-version 5 -O -parse-as-library -import-objc-header ios/Nucleo.h ios/Aplicativo.swift "$T/libquadra.a" \
  -framework UIKit -framework WebKit -framework Network -framework Security -framework CoreFoundation -lresolv -o "$APP/QuadraNBA"
sed "s/VERSAO/$V/g; s/PLATAFORMA/$PLAT/" ios/Info.plist > "$APP/Info.plist"; plutil -convert binary1 "$APP/Info.plist"
cp ios/icones/*.png "$APP/"
if [ -n "$DADOS" ]; then cp "$DADOS" "$APP/temporadas.zip"; fi
if [ $ALVO = simulador ]; then codesign -s - --force "$APP"; rm -rf saida/QuadraNBA.app; mv "$APP" saida/; echo "saida/QuadraNBA.app"
else O="$PWD/saida/QuadraNBA_${V}_iPhone.ipa"; rm -f "$O"; (cd "$T" && zip -qr -0 "$O" Payload); echo "$O"; fi
rm -rf "$T"
