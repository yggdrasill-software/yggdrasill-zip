# Bygge Yggdrasill Zip selv

Dette er hele kildekoden til Yggdrasill Zip (samme som versjonen på GitHub).

## Det du trenger
- **Go 1.27.4** fra https://go.dev/dl/ (velg Windows-installasjonen, trykk Neste til den er ferdig).
  Med nøyaktig denne versjonen blir `YggdrasillZip.exe` bit for bit lik fila på GitHub.
  Nyere Go virker også, men gir en litt annen fil.
- Internett første gang, så Go kan hente bibliotekene for 7z og rar (de står i `go.mod`).

## Enkleste måte
Dobbeltklikk `bygg.bat` i denne mappen. Den kjører testene og lager `YggdrasillZip.exe` her.

## Eller for hånd (PowerShell eller ledetekst i denne mappen)
```
go test .
go build -trimpath -buildvcs=false -ldflags "-H windowsgui -s -w" -o YggdrasillZip.exe .
```
Ikon, versjonsnummer og manifest ligger ferdig i `rsrc_windows_amd64.syso`.

## Kontroller at fila er lik den på GitHub
```
certutil -hashfile YggdrasillZip.exe SHA256
```
Tallet skal være det samme som SHA-256 i release notes på GitHub.

## Egen kopi av 7z-biblioteket
`third_party/sevenzip` er en kopi av github.com/bodgit/sevenzip v1.6.5 med én liten
endring: en øvre grense for antall filer i et 7z-hode, så en skadet fil ikke kan få
programmet til å gå tom for minne. Se `third_party/sevenzip/yggdrasill_limits.go`.

## Når du endrer ikon eller versjon
Rett `winres/winres.json` (og `AppVersion` i `feedback.go`, de må være like, ellers feiler en test, og `BuildDate` i `builddate.go`, datoen som vises i Om-vinduet), og lag syso-fila på nytt:
```
go install github.com/tc-hib/go-winres@latest
go-winres make --in winres/winres.json --arch amd64
```

## Fra Linux eller macOS
```
GOOS=windows GOARCH=amd64 go build -trimpath -buildvcs=false -ldflags "-H windowsgui -s -w" -o YggdrasillZip.exe .
```
Testene kjøres med `go test .`. Noen av testene bruker 7-Zip hvis det er installert, ellers hoppes de over.
Noen tester gjelder bare Windows.
