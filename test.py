#!/usr/bin/env python
# -*- coding: utf-8 -*-

"""
EyeBreak - 护眼提醒应用
测试脚本
"""

import os
import sys
import time
import unittest
import threading
from datetime import datetime, timedelta

class EyeBreakTests:
    """测试护眼提醒应用的主要功能"""

    @staticmethod
    def test_registry_access():
        """测试注册表访问权限（用于开机自启）"""
        if sys.platform != "win32":
            print("⏩ 跳过: 非Windows平台无需测试注册表")
            return True
            
        try:
            import winreg
            key_path = r"Software\Microsoft\Windows\CurrentVersion\Run"
            test_name = "_EyeBreak_Test_Key_"
            
            # 尝试打开注册表
            print("📝 测试: 注册表访问权限")
            key = winreg.OpenKey(winreg.HKEY_CURRENT_USER, key_path, 0, winreg.KEY_SET_VALUE)
            
            # 尝试写入测试值
            winreg.SetValueEx(key, test_name, 0, winreg.REG_SZ, "测试值")
            
            # 删除测试值
            winreg.DeleteValue(key, test_name)
            winreg.CloseKey(key)
            
            print("✅ 通过: 可以访问和修改注册表 (开机自启功能可用)")
            return True
        except Exception as e:
            print(f"❌ 失败: 无法访问注册表: {e}")
            print("   提示: 开机自启功能可能无法正常工作")
            return False

    @staticmethod
    def test_resource_access():
        """测试资源文件访问"""
        print("📝 测试: 资源文件访问")
        
        # 检查资源目录
        if not os.path.exists("resources"):
            print("❌ 失败: resources 目录不存在")
            return False
            
        # 检查图标文件
        if not os.path.exists("resources/icon.jpeg"):
            print("❌ 失败: 图标文件不存在")
            return False
        
        # 检查音频文件目录
        if not os.path.exists("resources/giao"):
            print("❌ 失败: 音频目录不存在")
            return False
            
        # 检查音频文件
        if not os.path.exists("resources/giao/giao.mp3"):
            print("❌ 失败: 音频文件不存在")
            return False
            
        print("✅ 通过: 所有资源文件可正常访问")
        return True
        
    @staticmethod
    def test_dependencies():
        """测试依赖项安装情况"""
        print("📝 测试: 检查依赖项")
        missing = []
        
        try:
            from PyQt5.QtWidgets import QApplication
            print("✅ PyQt5: 已安装")
        except ImportError:
            missing.append("PyQt5")
            print("❌ PyQt5: 未安装")
            
        try:
            from playsound import playsound
            print("✅ playsound: 已安装")
        except ImportError:
            missing.append("playsound")
            print("❌ playsound: 未安装")
            
        try:
            from PIL import Image
            print("✅ pillow: 已安装")
        except ImportError:
            missing.append("pillow")
            print("❌ pillow: 未安装")
            
        if missing:
            print(f"\n⚠️ 缺少依赖项: {', '.join(missing)}")
            print("  请运行: pip install -r requirements.txt")
            return False
        else:
            print("✅ 通过: 所有依赖项已安装")
            return True
            
    @staticmethod
    def run_all_tests():
        """运行所有测试"""
        print("==== EyeBreak 应用测试 ====\n")
        
        tests = [
            EyeBreakTests.test_dependencies,
            EyeBreakTests.test_resource_access,
            EyeBreakTests.test_registry_access
        ]
        
        results = []
        for test in tests:
            result = test()
            results.append(result)
            print("")
            
        print("==== 测试结果汇总 ====")
        if all(results):
            print("✅ 所有测试通过! 应用程序可以正常运行。")
        else:
            print("⚠️ 部分测试未通过。请修复上述问题后再运行应用。")
            
        print("\n如要运行应用程序，请执行: python eyebreak.py")

if __name__ == "__main__":
    EyeBreakTests.run_all_tests() 