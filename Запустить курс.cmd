@echo off
chcp 65001 >nul
cd /d "%~dp0"
set "GOEXE=go"
where go >nul 2>nul || set "GOEXE=C:\Program Files\Go\bin\go.exe"
echo Запускаю курс Go... Окно не закрывай, пока занимаешься. Остановить: Ctrl+C
"%GOEXE%" run ./cmd/web
pause
