; Simple NSIS installer for gg-exporter
; This is a minimal installer to copy the gg-exporter.exe to Program Files and create a shortcut
Name "gg-exporter"
OutFile "gg-exporter-installer.exe"
InstallDir "$PROGRAMFILES\gg-exporter"
Page Directory
Page InstFiles
Section "Install"
  SetOutPath "$INSTDIR"
  File "gg-exporter.exe"
  CreateDirectory "$SMPROGRAMS\\gg-exporter"
  CreateShortCut "$SMPROGRAMS\\gg-exporter\\gg-exporter.lnk" "$INSTDIR\\gg-exporter.exe"
  WriteRegStr HKLM "Software\\Microsoft\\Windows\\CurrentVersion\\Run" "gg-exporter" "$INSTDIR\\gg-exporter.exe"
SectionEnd

Section "Uninstall"
  Delete "$INSTDIR\\gg-exporter.exe"
  Delete "$SMPROGRAMS\\gg-exporter\\gg-exporter.lnk"
  DeleteRegKey HKLM "Software\\Microsoft\\Windows\\CurrentVersion\\Run" "gg-exporter"
  RMDir "$SMPROGRAMS\\gg-exporter"
  RMDir "$INSTDIR"
SectionEnd
