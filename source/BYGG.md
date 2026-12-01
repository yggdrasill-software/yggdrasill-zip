# Bygge Yggdrasill Zip 1.7 selv

Dette er hele kildekoden til Yggdrasill Zip 1.7 (samme som versjonen på GitHub).

## Det du trenger
- **Go 1.25 eller nyere** fra https://go.dev/dl/ (velg Windows-installasjonen, trykk Neste til den er ferdig).
- Internett første gang, så Go kan hente bibliotekene for 7z og rar (de står i `go.mod`).

## Enkleste måte
Dobbeltklikk `bygg.bat` i denne mappen. Den kjører testene og lager `YggdrasillZip.exe` her.

## Eller for hånd (PowerShell eller ledetekst i denne mappen)
```
go test .
go build -trimpath -ldflags "-H windowsgui -s -w" -o YggdrasillZip.exe .
```
Ikon, versjonsnummer og manifest ligger ferdig i `rsrc_windows_amd64.syso`.

## Når du endrer ikon eller versjon
Rett `winres/winres.json` (og `AppVersion` i `feedback.go`, de må være like, ellers feiler en test, og `BuildDate` i `builddate.go`, datoen som vises i Om-vinduet), og lag syso-fila på nytt:
```
go install github.com/tc-hib/go-winres@latest
go-winres make --in winres/winres.json --arch amd64
```

## Fra Linux eller macOS
```
GOOS=windows GOARCH=amd64 go build -trimpath -ldflags "-H windowsgui -s -w" -o YggdrasillZip.exe .
```
Testene kjøres med `go test .` (noen av dem bruker 7-Zip hvis det er installert, ellers hoppes de over).
