Windows Installer for gg-exporter

- Purpose: Install the Windows binary gg-exporter.exe produced by the CI workflow.
- How to use:
  1) Download gg-exporter-installer.exe from the latest Release.
  2) Run the installer and follow the prompts.
  3) The binary will be installed to C:\Program Files\gg-exporter by default with a desktop shortcut and a Run entry.
- After install, you can launch the exporter with appropriate flags:
  gg-exporter.exe -server "<zabbix_server>" -host "<host>" -interval 60
