# About

This executes a CLI application in a Windows Service while streaming its output to the terminal.

Before use, the target user (or one of its groups) must be granted the Logon as a service User Right.

The command is executed from a temporary Windows Service.

**NB** This registers the temporary Windows Service under the `HKEY_LOCAL_MACHINE\SYSTEM\CurrentControlSet\Services` registry key.

**NB** This registers this application Windows Event Log Source under the `HKEY_LOCAL_MACHINE\SYSTEM\CurrentControlSet\Services\EventLog\Application` registry key.

## Usage

Example usages:

```powershell
run-as-service.exe help
run-as-service.exe run --help
run-as-service.exe run whoami.exe /all
run-as-service.exe run --username administrator --password vagrant whoami.exe /all
run-as-service.exe run --username alice --password HeyH0Password! whoami.exe /all
run-as-service.exe run cmd.exe /c set
run-as-service.exe run cmd.exe /c exit 123
run-as-service.exe run cmd.exe /c set
run-as-service.exe run cmd.exe /c dir
run-as-service.exe run cmd.exe /c echo Quem não tem cão caça com gato.
run-as-service.exe run chcp.com
run-as-service.exe run powershell.exe -Command [Text.Encoding]::Default.CodePage
run-as-service.exe run powershell.exe -Command [Console]::InputEncoding
run-as-service.exe run powershell.exe -Command [Console]::OutputEncoding
run-as-service.exe run pwsh.exe -Command [Text.Encoding]::Default.CodePage
run-as-service.exe run pwsh.exe -Command [Console]::InputEncoding
run-as-service.exe run pwsh.exe -Command [Console]::OutputEncoding
run-as-service.exe run powershell.exe -Command echo "Quem não tem cão caça com gato."
run-as-service.exe run pwsh.exe -Command echo "Quem não tem cão caça com gato."
run-as-service.exe run --code-page 65001 .\run-as-service.exe dump-args Quem não tem cão caça com gato.
```

## Develop

```powershell
go run . run whoami.exe /all
```

## Release

```powershell
go build -ldflags "-w -s"
.\run-as-service.exe run whoami.exe /all
```
