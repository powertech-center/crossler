@echo off
rem Run commands in the build container from the project root.
setlocal

pushd "%~dp0.." || exit /b 1
set "IMAGE=ghcr.io/powertech-center/ubuntu/cross-go:latest"

if "%~1"=="" (
    docker.exe run -it --rm -v "%CD%:/workspace" -w /workspace %IMAGE%
) else (
    docker.exe run --rm -v "%CD%:/workspace" -w /workspace %IMAGE% %*
)
set "RESULT=%ERRORLEVEL%"
popd
exit /b %RESULT%
