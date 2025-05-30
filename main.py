#!/usr/bin/env python
# -*- coding: utf-8 -*-

"""
EyeBreak - 护眼提醒应用
主程序入口
"""

import sys
import os
from PyQt5.QtWidgets import QApplication
from eyebreak import EyeBreakApp

if __name__ == "__main__":
    app = QApplication(sys.argv)
    app.setQuitOnLastWindowClosed(False)  # 关闭窗口时不退出应用
    eye_break = EyeBreakApp()
    eye_break.start()
    sys.exit(app.exec_()) 