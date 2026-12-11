@echo off
chcp 65001 >nul
cd /d %~dp0

go mod tidy > log_mod_tidy.txt 2>&1
type log_mod_tidy.txt
pause