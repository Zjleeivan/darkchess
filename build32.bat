@echo off
chcp 65001 >nul 2>&1

echo ==========================================
echo Building DarkChess (Win32 GUI)...
echo ==========================================

:: 1. 清理旧文件
if exist darkchess.exe (
    echo Cleaning up old darkchess.exe...
    del /f /q darkchess.exe 2>nul
)

:: 2. 设置环境
set GOOS=windows
set GOARCH=386
set CGO_ENABLED=0

:: 3. 开始编译
echo Compiling...
go build -ldflags="-s -w -H=windowsgui" -o darkchess.exe

:: 4. 立即检查编译结果 (在运行其他命令之前!)
if %errorlevel% neq 0 (
    goto :build_failed
)

:: --- 成功分支 ---
echo.
echo [SUCCESS] Build completed!
echo File: darkchess.exe
echo Arch: Windows 32-bit (x86)
echo.
dir darkchess.exe
echo.
echo Done.
goto :end

:: --- 失败分支 ---
:build_failed
echo.
echo [FAILED] Build error occurred.
echo Please check your code or environment.
pause
exit /b 1

:end
pause