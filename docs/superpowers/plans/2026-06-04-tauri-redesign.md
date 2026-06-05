# EyeBreak Tauri Redesign Implementation Plan

> 当前修订：2026-06-05。本文档记录当前迁移分支的真实状态。旧的“独立 break overlay 窗口”计划已废弃，当前实现不会生成 `overlay.html`，不会保留 `src/overlay.tsx` / `BreakOverlayApp.tsx`，也不会通过 `show_break_overlay` 打开第二个窗口。

## 目标

将 EyeBreak 从旧 Python/PyQt 应用迁移为轻量、精致、稳定的 Tauri 2 桌面托盘 App：

- React + TypeScript + Tailwind CSS 负责主窗口体验。
- Rust/Tauri 负责配置、调度、托盘、自启动、通知和窗口控制。
- 主窗口提供倒计时、设置、测试休息和休息状态。
- 提醒到点后显示并聚焦主窗口，在原窗口内进入休息视图。

## 当前技术栈

- Tauri 2
- React
- TypeScript
- Tailwind CSS v4
- lucide-react
- Rust
- Vitest
- Cargo tests

Windows 工作站 Rust 环境：

```powershell
$env:RUSTUP_HOME='D:\Apps\dev\rustup'
$env:CARGO_HOME='D:\Apps\dev\cargo'
$env:PATH='D:\Apps\dev\cargo\bin;' + $env:PATH
```

`src-tauri/.cargo/config.toml` 固定 GNU target 使用 `rust-lld`。

## 当前文件结构

```text
package.json
index.html
vite.config.ts
tsconfig.json
tsconfig.app.json
tsconfig.node.json
src/
  main.tsx
  app/
    App.tsx
  components/
    BreakOverlay.tsx
    CountdownRing.tsx
    NumberStepper.tsx
    SettingRow.tsx
    StatusCard.tsx
    WindowShell.tsx
  lib/
    config.ts
    tauri.ts
    theme.ts
    time.ts
  stores/
    useAppStore.ts
  styles/
    index.css
    tokens.css
src-tauri/
  .cargo/
    config.toml
  capabilities/
    default.json
  src/
    commands/
      autostart.rs
      config.rs
      notification.rs
      timer.rs
      window.rs
    state/
      app_state.rs
      break_scheduler.rs
    main.rs
```

说明：`src/components/BreakOverlay.tsx` 是主窗口内嵌休息视图组件，不是独立窗口入口。

## 已完成范围

- Tauri/React 项目脚手架。
- 中文主界面。
- 倒计时主视觉。
- 黑白主题与系统主题跟随。
- 蓝绿色低刺激健康系配色。
- Rust 配置模型和旧配置迁移。
- Rust 调度器状态机。
- 后端后台 tick worker。
- 托盘菜单：显示、暂停/继续、测试休息、退出。
- 系统通知插件。
- 开机启动插件。
- JSON 配置持久化。
- 测试休息进入后端 `break` 状态。
- 到点显示主窗口，不再创建第二个提醒窗口。
- 删除旧 Python/PyQt 活跃实现文件。

## 当前提醒流程

```mermaid
sequenceDiagram
  participant Scheduler as Rust 调度器
  participant State as AppState
  participant Notify as 系统通知
  participant Window as 主窗口
  participant UI as React UI

  Scheduler->>State: tick(now)
  State-->>Scheduler: ReminderActions
  alt enableNotification
    Scheduler->>Notify: notify_break_due()
  end
  alt enablePopup
    Scheduler->>Window: show_main_window()
  end
  UI->>State: get_timer_snapshot()
  State-->>UI: status = break
  UI->>UI: 渲染内嵌休息视图
```

## 验证命令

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

## 手动验收

- 主窗口启动后显示中文护眼提醒界面。
- 没有下拉框，主题使用分段按钮。
- 窗口比例保持紧凑，不出现过长设置页。
- 浅色、深色、跟随系统均可切换。
- 点击“测试休息”不会出现空白弹窗。
- 点击“测试休息”后同一个主窗口进入“该休息了”视图。
- 休息视图支持跳过、暂停/继续、完成。
- 关闭主窗口后应用隐藏到托盘。
- 托盘菜单可以重新显示主窗口并退出应用。

## 后续建议

- 将组件名 `BreakOverlay` 逐步改为 `BreakView` 或 `RestView`，减少与旧窗口方案的命名混淆。
- 增加真实睡眠/唤醒场景手动测试记录。
- 如需恢复强提醒，应作为可选严格模式重新设计，不能复用旧的空白弹窗方案。
