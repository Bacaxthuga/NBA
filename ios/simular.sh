#!/bin/bash
# Instala saida/QuadraNBA.app em um iPhone simulado, percorre algumas páginas e guarda as telas em telas/.
# Uso: ios/simular.sh [rota...]
set -uo pipefail
cd "$(dirname "$0")/.."; mkdir -p telas; APP=br.quadranba.app
ROTAS=("$@"); [ $# -gt 0 ] || ROTAS=("" lesoes previsoes arremessos estatisticas studio/boletim calendario tarefas sobre)
ID=$(xcrun simctl list devices available -j | python3 -c "import json,sys;print([d['udid'] for v in json.load(sys.stdin)['devices'].values() for d in v if 'iPhone' in d['name']][-1])")
xcrun simctl list devices | grep "$ID"; xcrun simctl bootstatus "$ID" -b | tail -1
xcrun simctl install "$ID" saida/QuadraNBA.app || exit 1
abre() { SIMCTL_CHILD_QUADRA_ROTA="$1" xcrun simctl launch --terminate-running-process "$ID" $APP; }
vivo() { xcrun simctl spawn "$ID" launchctl list | grep -q $APP; }
foto() { xcrun simctl io "$ID" screenshot --type=jpeg "telas/$1.jpg" >/dev/null 2>&1; }
FALHA=0; n=0
for r in "${ROTAS[@]}"; do
  nome=$(printf '%02d_%s' $n "$(echo "${r:-inicio}" | tr '/' '-')"); n=$((n + 1))
  abre "$r"; sleep $([ $n = 1 ] && echo 30 || echo 15); foto "$nome"
  if vivo; then echo "aberto: ${r:-inicio}"; else echo "FECHOU: ${r:-inicio}"; FALHA=1; fi
done
# Sair do aplicativo e voltar: a porta local fecha e reabre.
xcrun simctl launch "$ID" com.apple.Preferences >/dev/null; sleep 8; xcrun simctl launch "$ID" $APP >/dev/null; sleep 6; foto volta; vivo && echo "aberto depois de voltar" || FALHA=1
xcrun simctl ui "$ID" appearance dark; abre ""; sleep 12; foto escuro
D=$(xcrun simctl get_app_container "$ID" $APP data)
find "$D/Library/Application Support/QuadraNBA" -maxdepth 1 | sed 's#.*/##'; cat "$D/Library/Application Support/QuadraNBA/quadra.log" 2>/dev/null | tail -40 | tee telas/quadra.log
cp ~/Library/Logs/DiagnosticReports/QuadraNBA* telas/ 2>/dev/null
exit $FALHA
