@echo off
chcp 65001 >nul
title SmsForwarder 客户端构建工具

echo ============================================
echo   SmsForwarderClient 构建脚本
echo ============================================
echo.

:: 检查 Node.js
where node >nul 2>&1
if %ERRORLEVEL% NEQ 0 (
    echo [错误] 未找到 Node.js，请先安装 Node.js 18+
    echo        下载地址: https://nodejs.org/
    pause
    exit /b 1
)

:: 检查 Go
where go >nul 2>&1
if %ERRORLEVEL% NEQ 0 (
    echo [错误] 未找到 Go，请先安装 Go 1.22+
    echo        下载地址: https://go.dev/dl/
    pause
    exit /b 1
)

:: 1. 构建前端
echo [1/3] 构建前端 React 应用...
cd /d "%~dp0frontend"
call npm install
if %ERRORLEVEL% NEQ 0 (
    echo [错误] npm install 失败
    pause
    exit /b 1
)
call npm run build
if %ERRORLEVEL% NEQ 0 (
    echo [错误] 前端构建失败
    pause
    exit /b 1
)
echo [完成] 前端构建成功

:: 2. 下载 Go 依赖
echo [2/3] 下载 Go 依赖...
cd /d "%~dp0backend"
go mod download
if %ERRORLEVEL% NEQ 0 (
    echo [错误] Go 依赖下载失败
    pause
    exit /b 1
)
echo [完成] Go 依赖下载成功

:: 3. 编译 Go 后端
echo [3/3] 编译 Go 后端...
go build -ldflags="-s -w" -o "%~dp0SmsForwarderClient.exe"
if %ERRORLEVEL% NEQ 0 (
    echo [错误] Go 编译失败
    pause
    exit /b 1
)
echo [完成] 编译成功

echo.
echo ============================================
echo   构建完成！
echo   输出文件: %~dp0SmsForwarderClient.exe
echo.
echo   使用方法:
echo     SmsForwarderClient.exe          以 Windows 服务运行
echo     SmsForwarderClient.exe install  安装为服务
echo     SmsForwarderClient.exe start    启动服务
echo     SmsForwarderClient.exe run      前台运行（调试）
echo     SmsForwarderClient.exe stop     停止服务
echo     SmsForwarderClient.exe remove   卸载服务
echo.
echo   访问 http://localhost:5432 使用客户端
echo ============================================
pause