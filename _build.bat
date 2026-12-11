@echo off
chcp 65001 >nul
cd /d %~dp0

set LOG=log_build.txt
set IMAGE_NAME=template_api:latest
set OUTPUT_TAR=bin\template_api.tar

echo Starting build... > %LOG%

if not exist bin mkdir bin

docker info >nul 2>&1
if %ERRORLEVEL% neq 0 (
    echo 0 - docker:not_running >> %LOG%
    echo 0 - docker:not_running (Run Docker Desktop)
    pause
    exit /b 1
)

echo Building Docker image (linux/amd64)...
docker build --platform linux/amd64 -t %IMAGE_NAME% . >> %LOG% 2>&1
if %ERRORLEVEL% neq 0 (
    echo 0 - docker:build >> %LOG%
    echo 0 - docker:build (Details in %LOG%)
    pause
    exit /b 1
)

echo Exporting image to %OUTPUT_TAR%...
docker save -o %OUTPUT_TAR% %IMAGE_NAME% >> %LOG% 2>&1
if %ERRORLEVEL% neq 0 (
    echo 0 - docker:save >> %LOG%
    echo 0 - docker:save (Подробности в %LOG%)
    pause
    exit /b 1
)

echo 1 - build:success >> %LOG%
echo 1 - build:success (Image saved in: %OUTPUT_TAR%)
pause