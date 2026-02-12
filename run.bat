@echo off
cd /d "%~dp0"
go build -o pgwatch-copilot.exe ./cmd/pgwatch-copilot
.\pgwatch-copilot.exe
pause
