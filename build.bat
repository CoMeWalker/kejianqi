@echo off
echo 构建键盘鼠标模拟器...

REM 检查Go是否安装
go version >nul 2>&1
if errorlevel 1 (
    echo 错误: 未找到Go。请安装Go 1.21或更高版本。
    pause
    exit /b 1
)

REM 下载依赖
echo 下载依赖...
go mod tidy

REM 构建程序
echo 构建程序...
go build -o key-simulator.exe

if errorlevel 1 (
    echo 构建失败!
    pause
    exit /b 1
)

echo.
echo 构建成功! 生成的文件: key-simulator.exe
echo.
echo 使用方法:
echo 1. 运行 key-simulator.exe
echo 2. 按照菜单提示进行配置
echo 3. 开始模拟操作
echo.
pause
