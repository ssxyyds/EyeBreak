#!/usr/bin/env python
# -*- coding: utf-8 -*-

"""
EyeBreak - 护眼提醒应用
主应用类
"""

import os
import sys
import time
import threading
import random
from datetime import datetime, timedelta
import json
from playsound import playsound
from PyQt5.QtWidgets import (QSystemTrayIcon, QMenu, QAction, 
                            QWidget, QVBoxLayout, QHBoxLayout, 
                            QLabel, QPushButton, QSlider, QSpinBox,
                            QCheckBox, QApplication, QMainWindow, QFrame, QDialog, QDesktopWidget,
                            QButtonGroup, QRadioButton, QMessageBox)
from PyQt5.QtCore import Qt, QTimer, pyqtSignal, QMetaObject, Q_ARG, QObject, QEvent
from PyQt5.QtGui import QIcon, QFont, QPixmap, QPainter, QPainterPath, QFontDatabase

# 默认配置
DEFAULT_CONFIG = {
    "interval": 20,      # 默认20分钟
    "volume": 80,        # 音量 0-100
    "auto_start": True,  # 开机自启
    "active": True,      # 是否开启提醒
    "show_dialog": True  # 是否显示弹框
}

# 应用资源路径
def resource_path(relative_path):
    """获取资源的绝对路径"""
    if hasattr(sys, '_MEIPASS'):
        # PyInstaller创建的临时文件夹
        base_path = sys._MEIPASS
    else:
        base_path = os.path.abspath(os.path.dirname(__file__))
    return os.path.join(base_path, relative_path)

class MainWindow(QWidget):
    """主窗口类"""
    
    def __init__(self, app):
        super().__init__()
        self.app = app
        self.init_ui()
        self.load_settings()
        
    def init_ui(self):
        """初始化UI界面 - Windows 11 风格"""
        self.setWindowTitle("护眼提醒")
        self.setWindowIcon(QIcon(resource_path("resources/icon.jpeg")))
        self.setFixedSize(400, 420)
        
        # 设置 Windows 11 风格样式表
        self.setStyleSheet("""
            QWidget {
                background-color: #ffffff;
                color: #202020;
                font-family: "Microsoft YaHei UI", "Microsoft YaHei", "Segoe UI", sans-serif;
            }
            QLabel {
                color: #202020;
                letter-spacing: 0.3px;
            }
            QPushButton {
                background-color: #0078d4;
                color: white;
                border: none;
                border-radius: 4px;
                padding: 8px 16px;
                font-weight: 500;
            }
            QPushButton:hover {
                background-color: #106ebe;
            }
            QPushButton:pressed {
                background-color: #005a9e;
            }
            QSpinBox {
                border: 1px solid #d1d1d1;
                border-radius: 4px;
                padding: 4px;
                background: white;
                selection-background-color: #0078d4;
            }
            QCheckBox {
                spacing: 8px;
            }
            QCheckBox::indicator {
                width: 18px;
                height: 18px;
                border-radius: 3px;
                border: 1px solid #d1d1d1;
            }
            QCheckBox::indicator:checked {
                background-color: #0078d4;
                border: 1px solid #0078d4;
            }
            QFrame[frameShape="4"] { /* HLine */
                color: #e0e0e0;
                height: 1px;
            }
        """)
        
        # 主布局
        main_layout = QVBoxLayout()
        main_layout.setSpacing(10)
        main_layout.setContentsMargins(15, 15, 15, 15)
        
        # 标题区域
        header_layout = QHBoxLayout()
        icon_label = QLabel()
        icon_pixmap = QIcon(resource_path("resources/icon.jpeg")).pixmap(28, 28)
        # 圆形图标处理
        rounded_pixmap = QPixmap(icon_pixmap.size())
        rounded_pixmap.fill(Qt.transparent)
        painter = QPainter(rounded_pixmap)
        painter.setRenderHint(QPainter.Antialiasing)
        path = QPainterPath()
        path.addEllipse(0, 0, icon_pixmap.width(), icon_pixmap.height())
        painter.setClipPath(path)
        painter.drawPixmap(0, 0, icon_pixmap)
        painter.end()
        
        icon_label.setPixmap(rounded_pixmap)
        title_label = QLabel("护眼提醒")
        title_font = QFont()
        title_font.setPointSize(14)
        title_font.setBold(True)
        title_font.setHintingPreference(QFont.PreferFullHinting)
        title_label.setFont(title_font)
        
        header_layout.addWidget(icon_label)
        header_layout.addWidget(title_label)
        header_layout.addStretch()
        main_layout.addLayout(header_layout)
        
        # 分隔线
        line = QFrame()
        line.setFrameShape(QFrame.HLine)
        line.setFrameShadow(QFrame.Sunken)
        main_layout.addWidget(line)
        
        # 状态区域
        self.status_label = QLabel("当前状态: 运行中")
        self.status_label.setAlignment(Qt.AlignCenter)
        status_font = QFont()
        status_font.setPointSize(12)
        status_font.setHintingPreference(QFont.PreferFullHinting)
        self.status_label.setFont(status_font)
        self.status_label.setStyleSheet("color: #107c10; font-weight: 500; margin-top: 5px;")
        main_layout.addWidget(self.status_label)
        
        # 下次提醒提示
        self.next_reminder_label = QLabel("下次提醒: 计算中...")
        self.next_reminder_label.setAlignment(Qt.AlignCenter)
        self.next_reminder_label.setStyleSheet("color: #666666; margin-bottom: 5px;")
        main_layout.addWidget(self.next_reminder_label)
        
        # 设置区域
        settings_widget = QWidget()
        settings_widget.setStyleSheet("""
            background-color: #f9f9f9; 
            border-radius: 8px;
            border: 1px solid #ebebeb;
        """)
        settings_layout = QVBoxLayout(settings_widget)
        settings_layout.setContentsMargins(15, 15, 15, 15)
        settings_layout.setSpacing(12)
        
        # 间隔设置
        interval_layout = QHBoxLayout()
        interval_label = QLabel("提醒间隔:")
        interval_label.setStyleSheet("font-weight: 500;")
        self.interval_spin = QSpinBox()
        self.interval_spin.setMinimum(1)
        self.interval_spin.setMaximum(120)
        self.interval_spin.setSuffix(" 分钟")
        self.interval_spin.setFixedWidth(80)
        self.interval_spin.setStyleSheet("font-size: 13px;")
        # 设置值变化时自动保存
        self.interval_spin.valueChanged.connect(self.auto_save_settings)
        
        interval_layout.addWidget(interval_label)
        interval_layout.addWidget(self.interval_spin)
        interval_layout.addStretch()
        settings_layout.addLayout(interval_layout)
        
        # 弹框设置
        dialog_layout = QHBoxLayout()
        self.show_dialog_check = QCheckBox("显示弹框提醒")
        self.show_dialog_check.setStyleSheet("font-size: 13px;")
        # 设置状态变化时自动保存
        self.show_dialog_check.stateChanged.connect(self.auto_save_settings)
        
        dialog_layout.addWidget(self.show_dialog_check)
        dialog_layout.addStretch()
        settings_layout.addLayout(dialog_layout)
        
        # 开机自启
        autostart_layout = QHBoxLayout()
        self.autostart_check = QCheckBox("开机自动启动")
        self.autostart_check.setStyleSheet("font-size: 13px;")
        # 设置状态变化时自动保存
        self.autostart_check.stateChanged.connect(self.auto_save_settings)
        
        autostart_layout.addWidget(self.autostart_check)
        autostart_layout.addStretch()
        settings_layout.addLayout(autostart_layout)
        
        # 分隔线
        settings_line = QFrame()
        settings_line.setFrameShape(QFrame.HLine)
        settings_line.setFrameShadow(QFrame.Sunken)
        settings_layout.addWidget(settings_line)
        
        # 测试按钮
        test_layout = QHBoxLayout()
        test_button = QPushButton("测试提醒效果")
        test_button.setStyleSheet("""
            background-color: #107c10;
            color: white;
            padding: 8px;
            border-radius: 4px;
            font-weight: 500;
            font-size: 13px;
        """)
        test_button.clicked.connect(self.test_notification)
        test_layout.addStretch()
        test_layout.addWidget(test_button)
        test_layout.addStretch()
        settings_layout.addLayout(test_layout)
        
        main_layout.addWidget(settings_widget)
        
        # 按钮区
        button_layout = QHBoxLayout()
        button_layout.setSpacing(10)
        
        # 暂停/恢复按钮
        self.toggle_button = QPushButton("暂停提醒")
        self.toggle_button.clicked.connect(self.toggle_active)
        
        # 退出按钮
        self.exit_button = QPushButton("退出程序")
        self.exit_button.setStyleSheet("background-color: #d83b01;")
        self.exit_button.clicked.connect(self.app.exit_app)
        
        button_layout.addWidget(self.toggle_button)
        button_layout.addWidget(self.exit_button)
        
        main_layout.addLayout(button_layout)
        
        # 版权信息
        copyright_label = QLabel("© 2024 护眼提醒")
        copyright_label.setStyleSheet("color: #999999; font-size: 9px;")
        copyright_label.setAlignment(Qt.AlignCenter)
        main_layout.addWidget(copyright_label)
        
        self.setLayout(main_layout)
        
    def load_settings(self):
        """从应用配置加载设置"""
        config = self.app.config
        
        self.interval_spin.setValue(config["interval"])
        self.autostart_check.setChecked(config["auto_start"])
        self.show_dialog_check.setChecked(config["show_dialog"])
        
        # 更新状态显示
        self.update_status_display()
        self.update_next_reminder()
        
    def update_status_display(self):
        """更新状态显示"""
        status_font = QFont()
        status_font.setPointSize(12)
        status_font.setHintingPreference(QFont.PreferFullHinting)
        
        if self.app.config["active"]:
            self.status_label.setText("当前状态: 运行中")
            self.status_label.setStyleSheet("color: #107c10; font-weight: 500; margin-top: 5px;")
            self.status_label.setFont(status_font)
            self.toggle_button.setText("暂停提醒")
            self.toggle_button.setStyleSheet("""
                background-color: #0078d4;
                color: white;
                border: none;
                border-radius: 4px;
                padding: 8px 16px;
                font-weight: 500;
            """)
        else:
            self.status_label.setText("当前状态: 已暂停")
            self.status_label.setStyleSheet("color: #d83b01; font-weight: 500; margin-top: 5px;")
            self.status_label.setFont(status_font)
            self.toggle_button.setText("启动提醒")
            self.toggle_button.setStyleSheet("""
                background-color: #107c10;
                color: white;
                border: none;
                border-radius: 4px;
                padding: 8px 16px;
                font-weight: 500;
            """)
            
    def update_next_reminder(self):
        """更新下次提醒显示"""
        if not self.app.config["active"]:
            self.next_reminder_label.setText("下次提醒: 已暂停")
            font = QFont()
            font.setPointSize(10)
            font.setHintingPreference(QFont.PreferFullHinting)
            self.next_reminder_label.setFont(font)
            return
        
        # 计算剩余时间（使用系统时间比较，而非依赖定时器）
        now = datetime.now()
        remaining = max(0, (self.app.next_break_time - now).total_seconds())
        
        # 格式化显示
        minutes = int(remaining // 60)
        seconds = int(remaining % 60)
        
        self.next_reminder_label.setText(f"下次提醒: {minutes}分{seconds}秒后")
        font = QFont()
        font.setPointSize(10)
        font.setHintingPreference(QFont.PreferFullHinting)
        self.next_reminder_label.setFont(font)
        
    def toggle_active(self):
        """切换提醒开关状态"""
        self.app.toggle_active()
        self.update_status_display()
        self.update_next_reminder()
        
    def auto_save_settings(self):
        """自动保存设置"""
        # 获取当前值
        interval = self.interval_spin.value()
        auto_start = self.autostart_check.isChecked()
        show_dialog = self.show_dialog_check.isChecked()
        
        # 检测是否有变化
        config = self.app.config
        restart_timer = (interval != config["interval"])
        auto_start_changed = (auto_start != config["auto_start"])
        
        # 更新配置
        config["interval"] = interval
        config["auto_start"] = auto_start
        config["show_dialog"] = show_dialog
        
        # 如需要，重启定时器
        if restart_timer and config["active"]:
            self.app.start_timer()
            
        # 设置开机自启
        if auto_start_changed:
            self.app.set_autostart(auto_start)
            
        # 保存配置
        self.app.save_config()
        
        # 更新显示
        self.update_next_reminder()
        
        # 显示保存成功提示
        self.app.tray_icon.showMessage(
            "设置已保存",
            f"提醒间隔已设为{interval}分钟",
            QSystemTrayIcon.Information,
            2000
        )

    def test_notification(self):
        """测试提醒效果"""
        self.app.test_notification()

class EyeBreakApp:
    """护眼提醒应用主类"""
    
    def __init__(self):
        # 初始化配置
        self.config_file = os.path.join(os.path.expanduser("~"), ".eyebreak.json")
        self.load_config()
        
        # 初始化系统托盘
        self.setup_tray()
        
        # 初始化设置窗口
        self.settings_window = None
        
        # 初始化主窗口
        self.main_window = None
        
        # 初始化定时器相关变量
        self.last_break_time = datetime.now()
        self.next_break_time = self.last_break_time + timedelta(minutes=self.config["interval"])
        
        # 初始化定时器 (使用QTimer替代线程)
        self.reminder_timer = QTimer()
        self.reminder_timer.timeout.connect(self.check_reminder)
        
        # 初始化提示更新定时器
        self.tooltip_timer = QTimer()
        self.tooltip_timer.timeout.connect(self.update_tooltip)
        self.tooltip_timer.start(10000)  # 10秒更新一次
        
        # 初始化UI更新定时器
        self.ui_update_timer = QTimer()
        self.ui_update_timer.timeout.connect(self.update_ui)
        self.ui_update_timer.start(1000)  # 1秒更新一次
        
    def load_config(self):
        """加载配置文件"""
        try:
            if os.path.exists(self.config_file):
                with open(self.config_file, "r", encoding="utf-8") as f:
                    self.config = json.load(f)
                # 确保所有键都存在
                for key in DEFAULT_CONFIG:
                    if key not in self.config:
                        self.config[key] = DEFAULT_CONFIG[key]
            else:
                self.config = DEFAULT_CONFIG.copy()
                self.save_config()
        except Exception as e:
            print(f"加载配置文件出错: {e}")
            self.config = DEFAULT_CONFIG.copy()
    
    def save_config(self):
        """保存配置到文件"""
        try:
            with open(self.config_file, "w", encoding="utf-8") as f:
                json.dump(self.config, f, indent=4)
        except Exception as e:
            print(f"保存配置文件出错: {e}")
    
    def setup_tray(self):
        """设置系统托盘图标和菜单 - macOS风格"""
        self.tray_icon = QSystemTrayIcon()
        
        # 处理图标为圆形
        icon_pixmap = QIcon(resource_path("resources/icon.jpeg")).pixmap(128, 128)
        rounded_pixmap = QPixmap(icon_pixmap.size())
        rounded_pixmap.fill(Qt.transparent)
        painter = QPainter(rounded_pixmap)
        painter.setRenderHint(QPainter.Antialiasing)
        path = QPainterPath()
        path.addEllipse(0, 0, icon_pixmap.width(), icon_pixmap.height())
        painter.setClipPath(path)
        painter.drawPixmap(0, 0, icon_pixmap)
        painter.end()
        
        self.tray_icon.setIcon(QIcon(rounded_pixmap))
        self.tray_icon.setToolTip("护眼提醒\n单击:打开主窗口\n中键点击:退出程序")
        
        # 创建托盘菜单 - macOS风格
        menu = QMenu()
        menu.setStyleSheet("""
            QMenu {
                background-color: #ffffff;
                border: 1px solid #cccccc;
                border-radius: 6px;
                padding: 5px;
                font-family: "Microsoft YaHei UI", "Microsoft YaHei", "Segoe UI", sans-serif;
                font-size: 9pt;
            }
            QMenu::item {
                padding: 6px 25px 6px 25px;
                border-radius: 4px;
            }
            QMenu::item:selected {
                background-color: #0069d9;
                color: white;
            }
            QMenu::separator {
                height: 1px;
                background-color: #eeeeee;
                margin: 5px 10px;
            }
        """)
        
        # 主窗口动作
        main_window_action = QAction("主界面")
        main_window_action.triggered.connect(self.show_main_window)
        menu.addAction(main_window_action)
        
        # 开关提醒动作
        self.toggle_action = QAction("停用提醒" if self.config["active"] else "启用提醒")
        self.toggle_action.triggered.connect(self.toggle_active)
        menu.addAction(self.toggle_action)
        
        # 设置动作
        settings_action = QAction("高级设置")
        settings_action.triggered.connect(self.show_settings)
        menu.addAction(settings_action)
        
        menu.addSeparator()
        
        # 退出动作
        exit_action = QAction("退出")
        exit_action.triggered.connect(self.exit_app)
        menu.addAction(exit_action)
        
        self.tray_icon.setContextMenu(menu)
        self.tray_icon.show()
        
        # 点击托盘图标显示主窗口
        self.tray_icon.activated.connect(self.tray_icon_activated)
    
    def tray_icon_activated(self, reason):
        """处理托盘图标点击事件"""
        if reason == QSystemTrayIcon.Trigger:  # 单击
            self.show_main_window()
        elif reason == QSystemTrayIcon.MiddleClick:  # 中键点击
            # 询问用户是否退出
            reply = QMessageBox.question(None, '退出确认', 
                '确定要退出护眼提醒应用吗？', 
                QMessageBox.Yes | QMessageBox.No, QMessageBox.No)
            
            if reply == QMessageBox.Yes:
                self.exit_app()
    
    def show_main_window(self):
        """显示主窗口"""
        if not self.main_window:
            self.main_window = MainWindow(self)
            
        # 将窗口移动到屏幕中央
        qr = self.main_window.frameGeometry()
        cp = QDesktopWidget().availableGeometry().center()
        qr.moveCenter(cp)
        self.main_window.move(qr.topLeft())
        
        self.main_window.show()
        self.main_window.raise_()
        self.main_window.activateWindow()
    
    def show_settings(self):
        """显示设置窗口"""
        if not self.settings_window:
            from settings import SettingsWindow
            self.settings_window = SettingsWindow(self)
        self.settings_window.show()
        self.settings_window.raise_()
        self.settings_window.activateWindow()
    
    def exit_app(self):
        """退出应用"""
        QApplication.quit()
    
    def start_timer(self):
        """启动定时器"""
        if self.reminder_timer.isActive():
            self.reminder_timer.stop()
        
        # 记录当前时间和下次提醒时间
        self.last_break_time = datetime.now()
        self.next_break_time = self.last_break_time + timedelta(minutes=self.config["interval"])
        
        # 每秒检查一次，而不是设置长时间的定时器
        self.reminder_timer.start(1000)  # 每秒检查一次
        
        self.update_tooltip()  # 立即更新提示
    
    def check_reminder(self):
        """检查是否应该触发提醒"""
        if not self.config["active"]:
            return
            
        now = datetime.now()
        if now >= self.next_break_time:
            self.play_reminder()
            # 更新下一次提醒时间
            self.last_break_time = now
            self.next_break_time = now + timedelta(minutes=self.config["interval"])
    
    def play_reminder(self):
        """播放提醒声音并根据设置显示提醒对话框"""
        try:
            # 更新上次休息时间
            self.last_break_time = datetime.now()
            
            # 播放提醒音效 (总是播放)
            sound_file = resource_path("resources/giao/giao.mp3")
            threading.Thread(target=lambda: playsound(sound_file), daemon=True).start()
            
            # 显示系统托盘通知
            self.tray_icon.showMessage(
                "护眼提醒",
                "该休息一下了！请看远方20秒，让眼睛得到放松。",
                QSystemTrayIcon.Information,
                5000
            )
            
            # 根据设置显示对话框
            if self.config.get("show_dialog", True):
                self.show_reminder_dialog()
            
            # 更新提示
            self.update_tooltip()
            
        except Exception as e:
            print(f"播放提醒声音出错: {e}")
            
    def show_reminder_dialog(self):
        """显示不阻塞的提醒对话框 - Windows 11风格"""
        dialog = QDialog(None, Qt.WindowStaysOnTopHint)
        dialog.setWindowTitle("护眼提醒")
        dialog.setWindowIcon(QIcon(resource_path("resources/icon.jpeg")))
        dialog.setFixedSize(380, 280)
        dialog.setStyleSheet("""
            QDialog {
                background-color: #fafafa;
                color: #202020;
                font-family: "Microsoft YaHei UI", "Microsoft YaHei", "Segoe UI", sans-serif;
                border-radius: 8px;
                border: 1px solid #e0e0e0;
            }
            QLabel {
                color: #202020;
                letter-spacing: 0.3px;
            }
            QPushButton {
                border-radius: 4px;
                padding: 8px 16px;
                font-weight: 500;
                border: none;
            }
            QPushButton:hover {
                background-color: #106ebe;
            }
        """)
        
        # 创建布局
        layout = QVBoxLayout(dialog)
        layout.setContentsMargins(20, 20, 20, 20)
        layout.setSpacing(15)
        
        # 标题
        title = QLabel("该休息一下了！")
        title.setAlignment(Qt.AlignCenter)
        title_font = QFont()
        title_font.setPointSize(16)
        title_font.setBold(True)
        title_font.setHintingPreference(QFont.PreferFullHinting)
        title.setFont(title_font)
        title.setStyleSheet("color: #0078d4;")
        layout.addWidget(title)
        
        # 提示内容
        tips = [
            "请看远方20秒，让眼睛得到放松",
            "眨眨眼睛，保持眼部湿润",
            "站起来活动一下，改善血液循环",
            "喝杯水，保持身体水分"
        ]
        tip = QLabel(random.choice(tips))
        tip.setWordWrap(True)
        tip.setAlignment(Qt.AlignCenter)
        tip_font = QFont()
        tip_font.setPointSize(10)
        tip_font.setHintingPreference(QFont.PreferFullHinting)
        tip.setFont(tip_font)
        tip.setStyleSheet("margin: 15px 0; font-size: 14px;")
        layout.addWidget(tip)
        
        # 倒计时标签
        countdown_label = QLabel("20")
        countdown_label.setAlignment(Qt.AlignCenter)
        countdown_font = QFont()
        countdown_font.setPointSize(36)
        countdown_font.setBold(True)
        countdown_font.setHintingPreference(QFont.PreferFullHinting)
        countdown_font.setStyleStrategy(QFont.PreferAntialias)
        countdown_label.setFont(countdown_font)
        countdown_label.setStyleSheet("color: #107c10; margin: 10px 0;")
        layout.addWidget(countdown_label)
        
        # 倒计时提示
        countdown_tip = QLabel("秒后自动关闭")
        countdown_tip.setAlignment(Qt.AlignCenter)
        countdown_tip_font = QFont()
        countdown_tip_font.setPointSize(9)
        countdown_tip_font.setHintingPreference(QFont.PreferFullHinting)
        countdown_tip.setFont(countdown_tip_font)
        countdown_tip.setStyleSheet("color: #666666; font-size: 12px; margin-top: -15px;")
        layout.addWidget(countdown_tip)
        
        # 按钮
        button_layout = QHBoxLayout()
        button_layout.setSpacing(10)
        
        # 跳过按钮
        skip_button = QPushButton("跳过")
        skip_button.setStyleSheet("""
            background-color: #6c757d;
            color: white;
            border-radius: 4px;
            padding: 8px 15px;
        """)
        skip_button.clicked.connect(dialog.reject)
        
        # 暂停/继续按钮
        pause_button = QPushButton("暂停")
        pause_button.setStyleSheet("""
            background-color: #ffb900;
            color: #202020;
            border-radius: 4px;
            padding: 8px 15px;
        """)
        
        # 我知道了按钮
        ok_button = QPushButton("我知道了")
        ok_button.setStyleSheet("""
            background-color: #0078d4;
            color: white;
            border-radius: 4px;
            padding: 8px 15px;
        """)
        ok_button.clicked.connect(dialog.accept)
        
        button_layout.addWidget(skip_button)
        button_layout.addWidget(pause_button)
        button_layout.addWidget(ok_button)
        layout.addLayout(button_layout)
        
        # 居中显示
        dialog_rect = dialog.frameGeometry()
        screen_center = QDesktopWidget().availableGeometry().center()
        dialog_rect.moveCenter(screen_center)
        dialog.move(dialog_rect.topLeft())
        
        # 倒计时定时器
        countdown = 20
        countdown_timer = QTimer(dialog)
        paused = False
        start_time = datetime.now()
        
        def update_countdown():
            nonlocal countdown, start_time
            if not paused:
                # 使用实际经过的时间计算倒计时
                elapsed = (datetime.now() - start_time).total_seconds()
                countdown = max(0, 20 - int(elapsed))
                countdown_label.setText(str(countdown))
                if countdown <= 0:
                    countdown_timer.stop()
                    dialog.accept()
                    
        def toggle_pause():
            nonlocal paused, start_time
            paused = not paused
            if paused:
                # 暂停时保存已过时间
                elapsed = (datetime.now() - start_time).total_seconds()
                pause_button.setText("继续")
                pause_button.setStyleSheet("""
                    background-color: #107c10;
                    color: white;
                    border-radius: 4px;
                    padding: 8px 15px;
                """)
                countdown_tip.setText("已暂停")
            else:
                # 继续时调整开始时间
                pause_duration = (datetime.now() - start_time).total_seconds() - elapsed
                start_time = datetime.now() - timedelta(seconds=elapsed)
                pause_button.setText("暂停")
                pause_button.setStyleSheet("""
                    background-color: #ffb900;
                    color: #202020;
                    border-radius: 4px;
                    padding: 8px 15px;
                """)
                countdown_tip.setText("秒后自动关闭")
                
        pause_button.clicked.connect(toggle_pause)
        countdown_timer.timeout.connect(update_countdown)
        countdown_timer.start(100)  # 更快的更新频率，100ms
        
        # 非模态显示对话框
        dialog.setModal(False)
        dialog.show()
    
    def set_autostart(self, enable):
        """设置开机自启"""
        # Windows 平台
        if sys.platform == "win32":
            import winreg
            key_path = r"Software\Microsoft\Windows\CurrentVersion\Run"
            app_name = "EyeBreak"
            
            try:
                key = winreg.OpenKey(winreg.HKEY_CURRENT_USER, key_path, 0, winreg.KEY_SET_VALUE)
                
                if enable:
                    # 获取程序路径
                    if getattr(sys, 'frozen', False):
                        # 打包后的可执行文件路径
                        app_path = sys.executable
                    else:
                        # 开发模式下的脚本路径 - 使用绝对路径
                        app_path = f'"{sys.executable}" "{os.path.abspath(sys.argv[0])}"'
                    
                    # 输出调试信息
                    print(f"设置开机自启: {app_path}")
                    
                    winreg.SetValueEx(key, app_name, 0, winreg.REG_SZ, app_path)
                    self.tray_icon.showMessage(
                        "设置已保存",
                        "护眼提醒将在开机时自动启动",
                        QSystemTrayIcon.Information,
                        2000
                    )
                else:
                    try:
                        winreg.DeleteValue(key, app_name)
                        self.tray_icon.showMessage(
                            "设置已保存",
                            "已取消开机自动启动",
                            QSystemTrayIcon.Information,
                            2000
                        )
                    except FileNotFoundError:
                        pass
                
                winreg.CloseKey(key)
                return True
            except Exception as e:
                print(f"设置开机自启动出错: {e}")
                self.tray_icon.showMessage(
                    "设置失败",
                    f"无法设置开机自启: {str(e)}",
                    QSystemTrayIcon.Warning,
                    3000
                )
                return False
        
        # 其他平台（Linux/Mac）的实现可以在这里添加
        return False
    
    def update_tooltip(self):
        """更新托盘图标提示文本，显示下一次提醒的倒计时"""
        if not self.config["active"]:
            self.tray_icon.setToolTip("护眼提醒 (已禁用)")
            return
            
        now = datetime.now()
        remaining = max(0, (self.next_break_time - now).total_seconds())
        
        minutes = int(remaining // 60)
        seconds = int(remaining % 60)
        
        tooltip = f"护眼提醒 - 下次提醒: {minutes}分{seconds}秒后"
        self.tray_icon.setToolTip(tooltip)
    
    def update_ui(self):
        """更新UI元素"""
        if self.main_window and self.main_window.isVisible():
            self.main_window.update_next_reminder()
    
    def start(self):
        """启动应用"""
        # 设置开机自启
        if self.config["auto_start"]:
            self.set_autostart(True)
        
        # 启动定时器（如果提醒功能已启用）
        if self.config["active"]:
            self.start_timer()
            # 显示启动通知
            self.tray_icon.showMessage(
                "护眼提醒已启动",
                f"将在{self.config['interval']}分钟后提醒您休息",
                QSystemTrayIcon.Information,
                3000
            )
        else:
            # 显示禁用通知
            self.tray_icon.showMessage(
                "护眼提醒已禁用",
                "右键点击托盘图标并选择\"启用提醒\"来开启",
                QSystemTrayIcon.Information,
                3000
            )
        
        # 立即更新提示
        self.update_tooltip()
        
        # 显示主窗口
        self.show_main_window()

    def toggle_active(self):
        """切换提醒开关状态"""
        self.config["active"] = not self.config["active"]
        self.toggle_action.setText("停用提醒" if self.config["active"] else "启用提醒")
        self.save_config()
        
        if self.config["active"]:
            self.start_timer()
        else:
            self.reminder_timer.stop()
            
        # 更新主窗口状态(如果存在)
        if self.main_window:
            self.main_window.update_status_display()
            self.main_window.update_next_reminder()

    def test_notification(self):
        """测试当前选择的提醒方式"""
        # 测试当前的提醒效果
        self.play_reminder()

    def stop_timer(self):
        """停止定时器"""
        if self.reminder_timer.isActive():
            self.reminder_timer.stop()

def main():
    """应用程序入口点"""
    # 启用高DPI缩放
    QApplication.setAttribute(Qt.AA_EnableHighDpiScaling, True)
    QApplication.setAttribute(Qt.AA_UseHighDpiPixmaps, True)
    
    # 强制开启抗锯齿
    QApplication.setAttribute(Qt.AA_UseSoftwareOpenGL, True)
    
    app = QApplication(sys.argv)
    
    # 加载并设置更好的字体渲染
    QApplication.setDesktopSettingsAware(False)
    font = QFont("Microsoft YaHei UI", 9)
    font.setHintingPreference(QFont.PreferFullHinting)
    # 启用字体平滑
    font.setStyleStrategy(QFont.PreferAntialias)
    QApplication.setFont(font)
    
    # 自定义应用程序字体数据库
    fontDB = QFontDatabase()
    fontFamilies = fontDB.families()
    
    # 按优先级尝试设置字体
    preferredFonts = ["Microsoft YaHei UI", "Microsoft YaHei", "Segoe UI", "SimHei", "sans-serif"]
    selectedFont = None
    
    for preferred in preferredFonts:
        if any(preferred.lower() in family.lower() for family in fontFamilies):
            selectedFont = preferred
            break
    
    if selectedFont:
        font = QFont(selectedFont, 9)
        font.setHintingPreference(QFont.PreferFullHinting)
        QApplication.setFont(font)
    
    eye_break = EyeBreakApp()
    eye_break.start()
    sys.exit(app.exec_())

if __name__ == "__main__":
    main() 