#!/usr/bin/env python
# -*- coding: utf-8 -*-

"""
EyeBreak - 护眼提醒应用
设置窗口类
"""

import os
from PyQt5.QtWidgets import (QDialog, QVBoxLayout, QHBoxLayout, 
                           QLabel, QPushButton, QSlider, QSpinBox,
                           QCheckBox, QGroupBox, QFormLayout)
from PyQt5.QtCore import Qt
from PyQt5.QtGui import QIcon

# 导入资源路径函数
from eyebreak import resource_path

class SettingsWindow(QDialog):
    """设置窗口类"""
    
    def __init__(self, app):
        super().__init__()
        self.app = app  # 主应用实例引用
        self.init_ui()
        self.load_settings()
    
    def init_ui(self):
        """初始化UI界面"""
        self.setWindowTitle("护眼提醒 - 设置")
        self.setWindowIcon(QIcon(resource_path("resources/icon.jpeg")))
        self.setMinimumWidth(400)
        self.setWindowFlags(self.windowFlags() & ~Qt.WindowContextHelpButtonHint)
        
        main_layout = QVBoxLayout()
        
        # 提醒设置组
        reminder_group = QGroupBox("提醒设置")
        reminder_layout = QFormLayout()
        
        # 时间间隔设置
        interval_layout = QHBoxLayout()
        self.interval_spin = QSpinBox()
        self.interval_spin.setMinimum(1)
        self.interval_spin.setMaximum(120)
        self.interval_spin.setSuffix(" 分钟")
        interval_layout.addWidget(self.interval_spin)
        
        reminder_layout.addRow("提醒间隔:", self.interval_spin)
        
        # 添加下次提醒时间提示
        self.next_reminder_label = QLabel("")
        self.interval_spin.valueChanged.connect(self.update_next_reminder_hint)
        reminder_layout.addRow("", self.next_reminder_label)
        
        # 音量设置
        volume_layout = QHBoxLayout()
        self.volume_slider = QSlider(Qt.Horizontal)
        self.volume_slider.setMinimum(0)
        self.volume_slider.setMaximum(100)
        self.volume_label = QLabel("80%")
        self.volume_slider.valueChanged.connect(self.update_volume_label)
        
        volume_layout.addWidget(self.volume_slider)
        volume_layout.addWidget(self.volume_label)
        
        reminder_layout.addRow("提醒音量:", volume_layout)
        
        # 播放测试按钮
        self.test_button = QPushButton("测试提醒音")
        self.test_button.clicked.connect(self.app.play_reminder)
        reminder_layout.addRow("", self.test_button)
        
        reminder_group.setLayout(reminder_layout)
        main_layout.addWidget(reminder_group)
        
        # 常规设置组
        general_group = QGroupBox("常规设置")
        general_layout = QVBoxLayout()
        
        # 开机自启动
        self.autostart_check = QCheckBox("开机自动启动")
        general_layout.addWidget(self.autostart_check)
        
        # 启用提醒
        self.active_check = QCheckBox("启用提醒")
        general_layout.addWidget(self.active_check)
        
        general_group.setLayout(general_layout)
        main_layout.addWidget(general_group)
        
        # 按钮区域
        button_layout = QHBoxLayout()
        self.save_button = QPushButton("保存")
        self.save_button.clicked.connect(self.save_settings)
        self.cancel_button = QPushButton("取消")
        self.cancel_button.clicked.connect(self.close)
        
        button_layout.addStretch()
        button_layout.addWidget(self.save_button)
        button_layout.addWidget(self.cancel_button)
        
        main_layout.addLayout(button_layout)
        
        self.setLayout(main_layout)
    
    def load_settings(self):
        """从应用配置加载设置"""
        config = self.app.config
        
        self.interval_spin.setValue(config["interval"])
        self.volume_slider.setValue(config["volume"])
        self.update_volume_label(config["volume"])
        self.autostart_check.setChecked(config["auto_start"])
        self.active_check.setChecked(config["active"])
        self.update_next_reminder_hint()
    
    def update_volume_label(self, value):
        """更新音量标签显示"""
        self.volume_label.setText(f"{value}%")
    
    def update_next_reminder_hint(self, value=None):
        """更新下次提醒时间提示"""
        if value is None:
            value = self.interval_spin.value()
        
        from datetime import datetime, timedelta
        next_time = datetime.now() + timedelta(minutes=value)
        time_str = next_time.strftime("%H:%M:%S")
        
        self.next_reminder_label.setText(f"下次提醒将在约 {time_str} 触发")
    
    def save_settings(self):
        """保存设置到应用配置"""
        # 获取当前值
        interval = self.interval_spin.value()
        volume = self.volume_slider.value()
        auto_start = self.autostart_check.isChecked()
        active = self.active_check.isChecked()
        
        # 检测是否有变化
        config = self.app.config
        restart_timer = (interval != config["interval"]) or (active != config["active"])
        
        # 更新配置
        config["interval"] = interval
        config["volume"] = volume
        
        # 处理自启动设置
        if auto_start != config["auto_start"]:
            config["auto_start"] = auto_start
            self.app.set_autostart(auto_start)
        
        # 处理启用状态
        if active != config["active"]:
            config["active"] = active
            self.app.toggle_action.setText("停用提醒" if active else "启用提醒")
        
        # 保存配置
        self.app.save_config()
        
        # 如需要，重启定时器
        if restart_timer:
            if active:
                self.app.start_timer()
            else:
                self.app.stop_timer()
        
        self.close() 