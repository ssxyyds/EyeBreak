# EyeBreak

EyeBreak 是一个轻量的 Windows 护眼提醒工具。默认每 20 分钟发出一条静音系统通知，建议看向远处 20 秒。提醒无需确认，忽略后仍按正常间隔运行。

## 使用

- 双击 `EyeBreak.exe` 打开设置；关闭窗口后继续在托盘运行，托盘菜单里的「退出」会结束进程。
- 主窗口显示下次提醒的倒计时和进度。提醒间隔为 1–180 分钟，休息时长为 5–300 秒；改好后按回车、点击别处或关窗，设置会自动保存。
- 「暂停提醒」保留剩余时间，「继续提醒」从剩余时间继续。托盘里的「稍后 5 分钟」将下次提醒改为 5 分钟后，之后按原间隔运行。
- 通知不打开主窗口、不抢焦点、不排队补发。锁屏、休眠或断开的会话暂停自动提醒，恢复后从新的间隔开始；手动暂停状态会保留。全屏、演示和勿扰时遵循 Windows 的通知设置。

## 登录时启动

打开「登录时启动」开关即可。它只为当前 Windows 用户注册，登录后直接进入托盘，不弹设置窗口，也不需要管理员权限。

自启记录指向当前运行的 `EyeBreak.exe`；请先把程序放在固定位置。移动或替换安装位置后，从新路径打开并重新启用。Windows「设置 → 应用 → 启动」仍可单独禁止它运行。

新设置保存在 `%LOCALAPPDATA%\EyeBreak\settings.json`。没有新设置时自动读取旧版 `%USERPROFILE%\.eyebreak.json` 的提醒间隔和休息时长，原文件保持不变。登录启动由新版开关控制，不从旧配置自动启用。

## 构建与运行

在 Windows PowerShell 中，使用 Go 1.24 或更新版本：

```powershell
.\scripts\build.ps1
.\dist\EyeBreak.exe
```

默认生成 x64 的 `dist\EyeBreak.exe`；运行时不需要 Go、浏览器、本地服务或 WebView。ARM64 构建使用 `.\scripts\build.ps1 -Architecture arm64`。

如果希望固定在当前用户的程序目录，先退出已运行的 EyeBreak，再执行：

```powershell
$exe = .\scripts\install.ps1
& $exe
```

安装脚本将可执行文件复制到 `%LOCALAPPDATA%\Programs\EyeBreak\EyeBreak.exe`，不会替你开启登录启动。

## 开发与验证

```powershell
go test ./...
go vet ./...
```

- `cmd/eyebreak`：Win32 窗口、消息循环、系统托盘与通知。托盘常驻时只等待下次提醒的计时器；倒计时刷新只在设置窗口打开时运行。
- `internal/reminder`：计时、暂缓、锁屏和休眠后的调度策略。
- `internal/settings`、`internal/startup`：配置迁移、持久化与当前用户的登录注册。
- 修改图标、DPI 清单或版本信息后，用 `go generate ./cmd/eyebreak` 从 `resources/winres.json` 重新生成 Windows 资源。普通构建直接使用已生成的资源。
