# EyeBreak

EyeBreak 是一个轻量桌面护眼提醒工具，当前版本已从旧的 Python/PyQt 实现迁移到 Tauri 2 + React + TypeScript + Tailwind CSS + Rust。

## 当前能力

- 托盘常驻，左键显示主窗口，菜单支持显示、暂停/继续、测试休息和退出。
- 主窗口以倒计时为核心，提醒到点后不再创建第二个弹窗，而是在主窗口内切换到休息视图。
- 提醒调度由 Rust 后端负责，使用绝对时间戳，降低窗口隐藏、系统睡眠/唤醒后的计时漂移风险。
- 支持暂停、继续、跳过、完成休息、测试休息、系统通知、开机启动。
- 支持浅色、深色、跟随系统主题，默认跟随系统；配色以低刺激蓝绿色健康系为主。
- 配置持久化到 `~/.eyebreak.json`，并兼容迁移旧 Python 版本的配置字段。

## 提醒策略

默认策略是温和提醒：

1. Rust 调度器判断休息到点。
2. 如果启用通知，发送系统通知。
3. 如果启用“到点显示”，显示并聚焦主窗口。
4. 主窗口进入内嵌休息状态，用户可选择跳过、暂停或完成。

项目不再使用独立的 overlay 页面或第二个置顶弹窗，因此不会再生成 `overlay.html`，也不会通过 `show_break_overlay` 打开额外窗口。

## 配置文件

当前配置示例：

```json
{
  "version": 1,
  "workIntervalMinutes": 20,
  "breakDurationSeconds": 20,
  "enablePopup": true,
  "enableNotification": true,
  "enableSound": false,
  "enableAutostart": true,
  "theme": "system",
  "strictMode": false
}
```

旧字段迁移规则：

- `interval` -> `workIntervalMinutes`
- `auto_start` -> `enableAutostart`
- `show_dialog` -> `enablePopup`，界面上显示为“到点显示”

## 开发

安装依赖：

```powershell
npm install
```

运行 Web 预览：

```powershell
npm run dev -- --host 127.0.0.1 --port 5173
```

运行 Tauri 开发版：

```powershell
$env:RUSTUP_HOME='D:\Apps\dev\rustup'
$env:CARGO_HOME='D:\Apps\dev\cargo'
$env:PATH='D:\Apps\dev\cargo\bin;' + $env:PATH
npm run tauri dev
```

## 验证

```powershell
npm run test
npm run build

$env:RUSTUP_HOME='D:\Apps\dev\rustup'
$env:CARGO_HOME='D:\Apps\dev\cargo'
$env:PATH='D:\Apps\dev\cargo\bin;' + $env:PATH
cd src-tauri
cargo test
cargo fmt --check
cd ..
npx tauri build --debug --no-bundle
```

调试构建产物位于：

```text
src-tauri\target\debug\eyebreak.exe
```

## 说明

- 旧 Python/PyQt 实现已从活跃项目中移除，包括 `eyebreak.py`、`main.py`、`settings.py`、`requirements.txt` 和旧打包脚本。
- `resources/` 保留为可复用资源目录，例如图标和提示音。
- 当前 Windows Rust 环境使用 `stable-x86_64-pc-windows-gnu` 与 `rust-lld`，配置位于 `src-tauri/.cargo/config.toml`。
