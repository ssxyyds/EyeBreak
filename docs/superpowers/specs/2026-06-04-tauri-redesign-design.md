# EyeBreak Tauri Redesign Design

> 当前状态：截至 2026-06-05，EyeBreak 已从 Python/PyQt 迁移到 Tauri 2 + React + TypeScript + Tailwind CSS + Rust。原先的独立 overlay 窗口方案已废弃，提醒到点后显示并聚焦主窗口，在主窗口内进入休息视图。

## 产品定位

EyeBreak 是轻量桌面护眼提醒工具，不是强管控、防沉迷或企业级监控软件。它的核心价值是稳定、温和、好看地提醒用户休息。

当前方向适合：

- 个人桌面护眼提醒。
- 精致托盘 App。
- 小型专注与休息控制台。

不做：

- 账户、云同步、AI 建议。
- 强制锁屏或全屏阻断。
- 企业端高权限监控。
- 复杂统计报表和过度游戏化。

## 当前 MVP 范围

- 托盘常驻。
- 主窗口倒计时。
- 默认 20-20-20 节奏。
- 暂停、继续、跳过、完成休息。
- 测试休息。
- 系统通知。
- 到点显示并聚焦主窗口。
- 主窗口内嵌休息视图。
- 开机启动。
- JSON 配置持久化。
- 迁移旧 Python 版本的 `~/.eyebreak.json`。

当前版本明确不再创建第二个提醒窗口，不再使用 `overlay.html`、`src/overlay.tsx`、`BreakOverlayApp.tsx` 或 `show_break_overlay`。

## 技术方向

前端负责展示和交互，Rust/Tauri 后端负责调度、配置、托盘、自启动、通知和窗口控制。调度器使用绝对时间戳，避免依赖 React 渲染循环。

推荐结构：

```text
src-tauri/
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

src/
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
```

备注：`BreakOverlay.tsx` 当前只是主窗口内的休息视图组件名，不代表独立 Tauri 窗口。

## 状态模型

```ts
export type AppStatus =
  | "running"
  | "paused"
  | "break"
  | "snoozed"
  | "disabled";
```

- `running`：工作计时中。
- `paused`：用户暂停提醒。
- `break`：休息计时中，主窗口显示休息视图。
- `snoozed`：延后提醒，后续可扩展。
- `disabled`：提醒关闭，后续可扩展。

## 配置模型

```ts
export type EyeBreakConfig = {
  version: 1;
  workIntervalMinutes: number;
  breakDurationSeconds: number;
  enablePopup: boolean;
  enableNotification: boolean;
  enableSound: boolean;
  enableAutostart: boolean;
  theme: "system" | "light" | "dark";
  strictMode: boolean;
};
```

`enablePopup` 是兼容旧配置的内部字段，界面文案使用“到点显示”。含义是提醒到点后显示并聚焦主窗口，而不是打开新弹窗。

## 视觉原则

颜值优先，但不依赖系统毛玻璃。视觉质量来自信息层级、比例、间距、字体、细边框、柔和阴影和少量动效。

主题策略：

- 默认 `system`，跟随系统浅色/深色。
- 浅色主题保持洁净、低对比。
- 深色主题保持安静、不压抑。
- 主色使用医疗与健康常见的蓝绿色低刺激色彩，传达安全、清爽、舒缓。

主窗口信息层级：

```text
EyeBreak                         运行中

          18:42
        距离下次休息

    [ 暂停提醒 ]   [ 测试休息 ]

今日 / 本次
  已休息             6 次
  休息时长           20 秒

设置
  主题               系统 / 浅色 / 深色
  工作间隔           20 分钟
  休息时长           20 秒
  到点显示           开
  开机启动           开
```

休息状态在同一个主窗口内显示：

```text
该休息了

          20

看向远处，放松眼睛。

[ 跳过 ] [ 暂停 ] [ 完成 ]
```

## 数据流

```mermaid
flowchart LR
  UI["React 主窗口"] -->|commands| Rust["Tauri commands"]
  Rust --> State["AppState"]
  State --> Scheduler["BreakScheduler"]
  Scheduler -->|snapshot| UI
  Scheduler --> Notify["系统通知"]
  Scheduler --> Window["显示/聚焦主窗口"]
  State --> Config["Versioned JSON Config"]
```

规则：

- React 不拥有权威计时。
- 配置变更通过 Tauri commands 写入 Rust 状态并持久化。
- 调度器 tick 后产生动作：通知、显示主窗口或无动作。
- 关闭主窗口只隐藏窗口，退出必须通过托盘或显式退出。

## 可靠性要求

- 使用绝对时间戳计算剩余时间。
- 系统睡眠/唤醒后通过当前时间重新计算状态。
- 配置缺失或损坏时回退默认值，必要时备份坏文件。
- 通知失败不能导致应用崩溃。
- 托盘在主窗口隐藏后仍可工作。
- 测试休息与自动提醒进入同一套后端状态。
- 不堆叠提醒窗口，因为当前策略不创建第二窗口。

## 验证范围

- `npm run test`
- `npm run build`
- `cargo test`
- `cargo fmt --check`
- `npx tauri build --debug --no-bundle`

手动检查：

- 主窗口打开、隐藏、再次显示正常。
- 托盘菜单显示、暂停/继续、测试休息、退出正常。
- 测试休息只聚焦主窗口，并在主窗口内显示休息视图。
- 到点提醒不会产生空白弹窗或无法关闭的新窗口。
- 主题可在系统、浅色、深色之间切换。
- 配置重启后保留。
