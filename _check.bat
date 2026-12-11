@echo off
chcp 65001 >nul
cd /d %~dp0

set LOG=log_check.txt
echo Starting checks... > %LOG%

echo Formatting code...
gofmt -w . >> %LOG% 2>&1
if %ERRORLEVEL% neq 0 (
    echo Error on gofmt >> %LOG%
    type %LOG%
    pause
    exit /b 1
)

echo Running go vet...
go vet ./... >> %LOG% 2>&1
if %ERRORLEVEL% neq 0 (
    echo Error on go vet >> %LOG%
    type %LOG%
    pause
    exit /b 1
)

where golangci-lint >nul 2>nul
if %ERRORLEVEL% equ 0 (
    echo Running golangci-lint...
    golangci-lint run >> %LOG% 2>&1
    if %ERRORLEVEL% neq 0 (
        echo Error on golangci-lint >> %LOG%
        type %LOG%
        pause
        exit /b 1
    )
)

echo Checks passed! >> %LOG%
type %LOG%
pause