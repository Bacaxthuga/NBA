@echo off
setlocal
chcp 65001 >nul
cd /d "%~dp0"
where go >nul 2>nul
if errorlevel 1 (
  echo O Go nao foi encontrado. Instale o Go 1.27.4 ou posterior em https://go.dev/dl/ e abra este arquivo de novo.
  goto falha
)
set GOOS=windows
set GOARCH=amd64
set CGO_ENABLED=0
if /i "%~1"=="rapido" goto compilar
echo Verificando o codigo...
go vet -buildvcs=false ./...
if errorlevel 1 goto falha
echo Rodando os testes...
go test -buildvcs=false ./...
if errorlevel 1 goto falha
:compilar
echo Gerando QuadraNBA.exe...
go build -mod=vendor -buildvcs=false -trimpath -ldflags "-H windowsgui -s -w" -o QuadraNBA.exe ./cmd/quadra
if errorlevel 1 goto falha
echo.
echo Pronto: %CD%\QuadraNBA.exe
echo Coloque as pastas Dados e Runtime ao lado dele (veja COMPILAR.txt).
if not defined QUADRA_SEM_PAUSA pause
exit /b 0
:falha
echo.
echo O executavel nao foi gerado.
if not defined QUADRA_SEM_PAUSA pause
exit /b 1
