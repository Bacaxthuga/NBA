Unicode true
SetCompressor /SOLID lzma
!include MUI2.nsh
!include LogicLib.nsh
Name "Quadra NBA"
OutFile "${SAIDA}"
InstallDir "$LOCALAPPDATA\Programs\QuadraNBA"
InstallDirRegKey HKCU "Software\QuadraNBA" "Pasta"
RequestExecutionLevel user
!ifdef ASSINAR
  !uninstfinalize '${ASSINAR}' = 0
!endif
VIProductVersion "${VERSAO}.0"
VIAddVersionKey /LANG=1046 ProductName "Quadra NBA"
VIAddVersionKey /LANG=1046 FileDescription "Instalador do Quadra NBA"
VIAddVersionKey /LANG=1046 FileVersion "${VERSAO}"
VIAddVersionKey /LANG=1046 LegalCopyright "Projeto pessoal, sem vínculo com a NBA"
!define MUI_ICON "${RECURSOS}/quadra.ico"
!define MUI_UNICON "${RECURSOS}/quadra.ico"
!define MUI_FINISHPAGE_RUN "$INSTDIR\QuadraNBA.exe"
!define MUI_FINISHPAGE_RUN_TEXT "Abrir o Quadra NBA"
!insertmacro MUI_PAGE_WELCOME
!insertmacro MUI_PAGE_DIRECTORY
!insertmacro MUI_PAGE_INSTFILES
!insertmacro MUI_PAGE_FINISH
!insertmacro MUI_UNPAGE_CONFIRM
!insertmacro MUI_UNPAGE_INSTFILES
!insertmacro MUI_LANGUAGE "PortugueseBR"

!macro FECHADO un
Function ${un}Fechado
  tenta:
  ${If} ${FileExists} "$INSTDIR\QuadraNBA.exe"
    ClearErrors
    FileOpen $0 "$INSTDIR\QuadraNBA.exe" a
    ${If} ${Errors}
      MessageBox MB_RETRYCANCEL|MB_ICONEXCLAMATION "O Quadra NBA está aberto. Feche a janela (ou desligue o serviço em Tarefas e dados) e tente de novo." /SD IDCANCEL IDRETRY tenta
      Abort
    ${EndIf}
    FileClose $0
  ${EndIf}
FunctionEnd
!macroend
!insertmacro FECHADO ""
!insertmacro FECHADO "un."

Section "Quadra NBA"
  Call Fechado
  SetOutPath "$INSTDIR"
  File /r /x Dados /x Runtime "${PASTA}/*.*"
  RMDir /r "$INSTDIR\Runtime"
  SetOutPath "$INSTDIR\Runtime"
  File /r "${PASTA}/Runtime/*.*"
  ; Uma base já atualizada pelo aplicativo é preservada; só entram as temporadas que faltam.
  SetOverwrite off
  SetOutPath "$INSTDIR\Dados"
  File /r "${PASTA}/Dados/*.*"
  SetOverwrite on
  SetOutPath "$INSTDIR"
  CreateShortcut "$SMPROGRAMS\Quadra NBA.lnk" "$INSTDIR\QuadraNBA.exe"
  CreateShortcut "$DESKTOP\Quadra NBA.lnk" "$INSTDIR\QuadraNBA.exe"
  WriteUninstaller "$INSTDIR\Desinstalar.exe"
  WriteRegStr HKCU "Software\QuadraNBA" "Pasta" "$INSTDIR"
  !define D "Software\Microsoft\Windows\CurrentVersion\Uninstall\QuadraNBA"
  WriteRegStr HKCU "${D}" "DisplayName" "Quadra NBA"
  WriteRegStr HKCU "${D}" "DisplayVersion" "${VERSAO}"
  WriteRegStr HKCU "${D}" "DisplayIcon" "$INSTDIR\QuadraNBA.exe"
  WriteRegStr HKCU "${D}" "UninstallString" '"$INSTDIR\Desinstalar.exe"'
  WriteRegDWORD HKCU "${D}" "NoModify" 1
  WriteRegDWORD HKCU "${D}" "NoRepair" 1
  ; WebView2: chaves por máquina e por usuário
  !define G "Software\Microsoft\EdgeUpdate\Clients\{F3017226-FE2A-4295-8BDF-00C3A9A7E4C5}"
  SetRegView 32
  ReadRegStr $1 HKLM "${G}" "pv"
  ${If} $1 == ""
  ${OrIf} $1 == "0.0.0.0"
    ReadRegStr $1 HKCU "${G}" "pv"
  ${EndIf}
  SetRegView lastused
  ${If} $1 == ""
  ${OrIf} $1 == "0.0.0.0"
    MessageBox MB_YESNO|MB_ICONINFORMATION "O Microsoft Edge WebView2 não foi encontrado neste computador. O Quadra NBA precisa dele para abrir a janela.$\r$\n$\r$\nAbrir a página oficial de download da Microsoft?" /SD IDNO IDNO fim
    ExecShell "open" "https://developer.microsoft.com/microsoft-edge/webview2/#download-section"
  ${EndIf}
  fim:
SectionEnd

Section "Uninstall"
  Call un.Fechado
  DeleteRegValue HKCU "Software\Microsoft\Windows\CurrentVersion\Run" "QuadraNBA"
  Delete "$SMPROGRAMS\Quadra NBA.lnk"
  Delete "$DESKTOP\Quadra NBA.lnk"
  RMDir /r "$INSTDIR\Runtime"
  RMDir /r "$INSTDIR\Dados"
  RMDir /r "$INSTDIR\Anterior"
  Delete "$INSTDIR\QuadraNBA.exe"
  Delete "$INSTDIR\*.txt"
  Delete "$INSTDIR\Desinstalar.exe"
  RMDir "$INSTDIR"
  DeleteRegKey HKCU "Software\Microsoft\Windows\CurrentVersion\Uninstall\QuadraNBA"
  DeleteRegKey HKCU "Software\QuadraNBA"
  ; Preferências, notas e histórico continuam em %LOCALAPPDATA%\QuadraNBA.
SectionEnd
