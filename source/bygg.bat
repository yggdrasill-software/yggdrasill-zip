@echo off
rem Bygger YggdrasillZip.exe i denne mappen. Krever Go 1.25+ (https://go.dev/dl/).
cd /d "%~dp0"
echo Kjorer testene...
go test .
if errorlevel 1 goto feil
echo Bygger YggdrasillZip.exe...
go build -trimpath -ldflags "-H windowsgui -s -w" -o YggdrasillZip.exe .
if errorlevel 1 goto feil
echo.
echo Ferdig: %~dp0YggdrasillZip.exe
pause
exit /b 0
:feil
echo.
echo Noe gikk galt, se meldingene over.
pause
exit /b 1
