@echo off
chcp 65001 > nul
echo ===== 护眼提醒应用打包工具 =====
echo.

REM 检查Python环境
echo 检查Python环境...
where python >nul 2>nul
if %errorlevel% neq 0 (
    echo 错误：未找到Python，请安装Python并添加到PATH中
    pause
    exit /b 1
)

REM 检查虚拟环境
if not exist venv (
    echo 创建虚拟环境...
    python -m venv venv
    if %errorlevel% neq 0 (
        echo 创建虚拟环境失败
        pause
        exit /b 1
    )
)

REM 激活虚拟环境
echo 激活虚拟环境...
call venv\Scripts\activate

REM 安装依赖
echo 安装项目依赖...
pip install -r requirements.txt
if %errorlevel% neq 0 (
    echo 安装依赖失败
    pause
    exit /b 1
)

REM 运行构建脚本
echo 开始构建应用程序...
python build.py
if %errorlevel% neq 0 (
    echo 构建失败
    pause
    exit /b 1
)

echo.
echo 构建完成！可执行文件位于 dist 目录。
echo.

REM 关闭虚拟环境
deactivate

pause 