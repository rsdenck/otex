Windows Installer for otex-gglobal

- Purpose: Install the Windows binary otex-gglobal.exe produced by the CI workflow.
- How to use:
  1) Download otex-gglobal-installer.exe from the latest Release.
  2) Run the installer and follow the prompts.
  3) The binary will be installed to C:\Program Files\otex-gglobal by default with a desktop shortcut and a Run entry.
- After install, you can launch the exporter with appropriate flags:
  otex-gglobal.exe -server "<zabbix_server>" -host "<host>" -interval 60
