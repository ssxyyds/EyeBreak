#!/usr/bin/env python
# -*- coding: utf-8 -*-

"""
构建脚本 - 将EyeBreak应用打包成单个exe文件
"""

import os
import sys
import shutil
import subprocess

def build_exe():
    """使用PyInstaller构建可执行文件"""
    print("=== 开始构建EyeBreak应用 ===")
    
    # 清理旧的构建文件
    if os.path.exists("dist"):
        print("清理旧的构建文件...")
        shutil.rmtree("dist", ignore_errors=True)
    if os.path.exists("build"):
        shutil.rmtree("build", ignore_errors=True)
    if os.path.exists("*.spec"):
        for file in os.listdir("."):
            if file.endswith(".spec"):
                os.remove(file)
    
    # 构建命令
    build_cmd = [
        "pyinstaller",
        "--noconfirm",
        "--clean",
        "--windowed",
        "--onefile",
        "--name=EyeBreak",
        "--icon=resources/icon.jpeg",
        "--add-data=resources;resources",
        "eyebreak.py"
    ]
    
    # 执行构建
    print("执行构建命令: {}".format(" ".join(build_cmd)))
    try:
        subprocess.run(build_cmd, check=True)
        print("\n=== 构建完成! ===")
        print("可执行文件位于: dist/EyeBreak.exe")
    except subprocess.CalledProcessError as e:
        print("\n构建失败: {}".format(e))
        return False
    
    return True

if __name__ == "__main__":
    build_exe() 