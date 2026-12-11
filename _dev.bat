@echo off
chcp 65001 >nul
cd /d %~dp0

REM Если установлен air для watch-режима, можно заменить на: air
go run ./cmd/api
pause