; Installs for the current user only, so no administrator password is needed.
Unicode true
!include "MUI2.nsh"
!ifndef VERSION
  !define VERSION "0.0.0"
!endif
!define UNINST "Software\Microsoft\Windows\CurrentVersion\Uninstall\Pick123"

Name "Pick123"
OutFile "..\build\bin\Pick123-Setup.exe"
InstallDir "$LOCALAPPDATA\Programs\Pick123"
RequestExecutionLevel user
SetCompressor /SOLID lzma
BrandingText "Pick123 ${VERSION}"

!define MUI_ICON "..\build\windows\icon.ico"
!define MUI_UNICON "..\build\windows\icon.ico"
!define MUI_FINISHPAGE_RUN "$INSTDIR\Pick123.exe"
!define MUI_FINISHPAGE_RUN_TEXT "Open Pick123"
!insertmacro MUI_PAGE_INSTFILES
!insertmacro MUI_PAGE_FINISH
!insertmacro MUI_UNPAGE_CONFIRM
!insertmacro MUI_UNPAGE_INSTFILES
!insertmacro MUI_LANGUAGE "English"

Section
  SetOutPath "$INSTDIR"
  File "..\build\bin\Pick123.exe"
  WriteUninstaller "$INSTDIR\Uninstall.exe"
  CreateShortcut "$SMPROGRAMS\Pick123.lnk" "$INSTDIR\Pick123.exe"
  CreateShortcut "$DESKTOP\Pick123.lnk" "$INSTDIR\Pick123.exe"
  ; right-click a folder > Sort with Pick123
  WriteRegStr HKCU "Software\Classes\Directory\shell\Pick123" "" "Sort with Pick123"
  WriteRegStr HKCU "Software\Classes\Directory\shell\Pick123" "Icon" "$INSTDIR\Pick123.exe"
  WriteRegStr HKCU "Software\Classes\Directory\shell\Pick123\command" "" '"$INSTDIR\Pick123.exe" "%1"'
  WriteRegStr HKCU "${UNINST}" "DisplayName" "Pick123"
  WriteRegStr HKCU "${UNINST}" "DisplayVersion" "${VERSION}"
  WriteRegStr HKCU "${UNINST}" "Publisher" "Jason Nababan"
  WriteRegStr HKCU "${UNINST}" "DisplayIcon" "$INSTDIR\Pick123.exe"
  WriteRegStr HKCU "${UNINST}" "UninstallString" '"$INSTDIR\Uninstall.exe"'
  WriteRegStr HKCU "${UNINST}" "QuietUninstallString" '"$INSTDIR\Uninstall.exe" /S'
  WriteRegDWORD HKCU "${UNINST}" "NoModify" 1
  WriteRegDWORD HKCU "${UNINST}" "NoRepair" 1
SectionEnd

Section "Uninstall"
  Delete "$INSTDIR\Pick123.exe"
  Delete "$INSTDIR\Uninstall.exe"
  RMDir "$INSTDIR"
  Delete "$SMPROGRAMS\Pick123.lnk"
  Delete "$DESKTOP\Pick123.lnk"
  DeleteRegKey HKCU "Software\Classes\Directory\shell\Pick123"
  DeleteRegKey HKCU "${UNINST}"
SectionEnd
