#!/bin/bash
# Instala saida/QuadraNBA.app em um iPhone simulado, percorre algumas páginas e guarda as telas em telas/.
# Uso: ios/simular.sh [rota...]; APARELHO escolhe o modelo e PREFIXO entra no nome das telas.
set -uo pipefail
lim() { perl -e 'alarm shift; exec @ARGV' "$@"; } # o macOS não tem o comando timeout
cd "$(dirname "$0")/.."; mkdir -p telas; APP=br.quadranba.app
ROTAS=("$@"); [ $# -gt 0 ] || ROTAS=("" lesoes jogo/0022600316 previsoes/0022600462 studio/boletim calendario "jogador/201939?aba=arremessos")
ID=$(xcrun simctl list devices available -j | APARELHO="${APARELHO:-iPhone 16}" python3 -c "import json,os,sys;v=[d for v in json.load(sys.stdin)['devices'].values() for d in v if 'iPhone' in d['name']];print(([d for d in v if d['name']==os.environ['APARELHO']] or v)[-1]['udid'])")
P=${PREFIXO:-}
xcrun simctl list devices | grep "$ID"; date +%T; lim 420 xcrun simctl bootstatus "$ID" -b; date +%T
lim 180 xcrun simctl install "$ID" saida/QuadraNBA.app || exit 1
abre() { SIMCTL_CHILD_QUADRA_ROTA="$1" lim 150 xcrun simctl launch --terminate-running-process "$ID" $APP; }
vivo() { for _ in 1 2 3; do lim 45 xcrun simctl spawn "$ID" launchctl list 2>/dev/null | grep $APP >/dev/null && return; sleep 5; done; return 1; } # em Mac lento, a lista demora a responder
foto() { lim 60 xcrun simctl io "$ID" screenshot --type=jpeg "telas/$P$1.jpg" >/dev/null 2>&1; }
FALHA=0; n=0
for r in "${ROTAS[@]}"; do
  nome=$(printf '%02d_%s' $n "$(echo "${r:-inicio}" | tr '/?=' '---')"); n=$((n + 1))
  date +%T; abre "$r"; case $r in ''|jogo/*) sleep 40 ;; *) sleep 15 ;; esac; foto "$nome"
  if vivo; then echo "aberto: ${r:-inicio}"; else echo "FECHOU: ${r:-inicio}"; FALHA=1; fi
done
# Sair do aplicativo e voltar: a porta local fecha e reabre.
lim 60 xcrun simctl launch "$ID" com.apple.Preferences >/dev/null; sleep 8; lim 60 xcrun simctl launch "$ID" $APP >/dev/null; sleep 6; foto volta; vivo && echo "aberto depois de voltar" || FALHA=1
xcrun simctl ui "$ID" appearance dark; abre ""; sleep 12; foto escuro
D=$(xcrun simctl get_app_container "$ID" $APP data)
find "$D/Library/Application Support/QuadraNBA" -maxdepth 1 | sed 's#.*/##'; cat "$D/Library/Application Support/QuadraNBA/quadra.log" 2>/dev/null | tail -40 | tee "telas/${P}quadra.log"
cp ~/Library/Logs/DiagnosticReports/QuadraNBA* telas/ 2>/dev/null
xcrun simctl shutdown "$ID"
exit $FALHA
