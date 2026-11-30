; Simple NSIS installer for otex-gglobal
; This is a minimal installer to copy the otex-gglobal.exe to Program Files and create a shortcut
Name "otex-gglobal"
OutFile "otex-gglobal-installer.exe"
InstallDir "$PROGRAMFILES\otex-gglobal"
Page Directory
Page InstFiles
Section "Install"
  SetOutPath "$INSTDIR"
  File "otex-gglobal.exe"
  CreateDirectory "$SMPROGRAMS\\otex-gglobal"
  CreateShortCut "$SMPROGRAMS\\otex-gglobal\\otex-gglobal.lnk" "$INSTDIR\\otex-gglobal.exe"
  WriteRegStr HKLM "Software\\Microsoft\\Windows\\CurrentVersion\\Run" "otex-gglobal" "$INSTDIR\\otex-gglobal.exe"
SectionEnd

Section "Uninstall"
  Delete "$INSTDIR\\otex-gglobal.exe"
  Delete "$SMPROGRAMS\\otex-gglobal\\otex-gglobal.lnk"
  DeleteRegKey HKLM "Software\\Microsoft\\Windows\\CurrentVersion\\Run" "otex-gglobal"
  RMDir "$SMPROGRAMS\\otex-gglobal"
  RMDir "$INSTDIR"
SectionEnd
