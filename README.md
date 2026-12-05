# MaaGO

MaaGO 是一个使用 **Go + Wails v3 + React** 编写的 MAA（MaaAssistantArknights）桌面客户端，参考 LeviLauncher 的界面结构与视觉风格。

已通过 MaaCore 的 C API（`AsstCaller`）接入真实核心；自定义 MaaCore 与依赖 DLL、ADB 放在 `core/`，官方 MAA 完整包和共用资源放在 `base/`，不会散落在程序根目录。

## 文档

- [使用说明（目录、首次运行、任务、日志、排障）](./docs/usage.zh-CN.md)
- [core 运行目录清单](./docs/core-runtime.zh-CN.md)
- [代理与下载说明](./docs/proxy.zh-CN.md)

## Nightly

GitHub Actions 每天 **04:00（Asia/Shanghai）** 检查一次源码；只有 `main.go`、`internal/`、`frontend/`、`bridge/`、`build/`、`scripts/`、`Taskfile.yml` 等程序代码相对上一次 nightly 有变化时才构建。只改 `docs/` 或 README 会跳过，不会空跑。

下载 `nightly` Release 里的 `MaaGO-nightly-windows-x64.zip`，解压后直接运行 `MaaGO.exe`。**发布包只有 `MaaGO.exe` 一个文件**，不再附带 `core/` 和 `base/`：

- 首次运行时 MaaGO 会在后台自动下载 MaaCore nightly、官方 MAA 底包（含资源和官方核心）、ADB 与 RDP 控制单元，下载完成后重启即可使用；
- 之后可以在“设置 → 更新”里单独更新核心、资源底包、资源覆盖和前置运行库；
- 下载内容都放在 `MaaGO.exe` 旁边的 `core/`、`base/`，卸载时删掉程序目录即可。

`nightly` Release 还会附带 `MaaWin32ControlUnit.dll`（MaaGO 的 RDP 控制单元），它由 MaaGO 在安装核心时自动下载，不需要手动处理。

## 功能

- Wails v3 无边框窗口、自绘标题栏、窗口尺寸持久化
- 侧边栏 + 顶栏导航（圆角联体背景）
- 仪表盘：运行状态、连接检测、定时计划、任务概览、最近日志
- 任务页
  - 6 个核心任务：开始唤醒、理智作战、基建换班、自动公招、信用收支、领取奖励
  - 理智作战关卡弹窗：按主线/资源/活动/剿灭分页，多选并按优先级排序，运行时跳过未开放关卡
  - 拖动排序、启用/停用、添加/删除、单任务运行
  - 按任务类型渲染参数表单
  - 实时日志、运行进度、停止任务
- 日志页：级别过滤、搜索、自动滚动、清空、打开日志目录 / 核心日志 / 失败截图
- 设置页
  - 连接：ADB 地址、自动检测、模拟器端口扫描、ADB 路径、触控模式、截图增强；Win32 窗口模式（PC 客户端、截图/鼠标/键盘方式）；RDP 远程机器模式（NLA 连接、内嵌预览、自定义控制单元；不创建代理窗口）
  - 运行：客户端类型、阻止休眠、屏幕常亮、开机启动、运行时长上限
  - 性能：OCR 推理设备（CPU / GPU DirectML）、GPU 设备号，重启生效
  - 定时：可添加多个每天执行时间点，每个时间点单独设置星期和强制重启，支持开始前通知
  - 通知：Windows 系统通知（完成/出错/定时前）
  - 外观：浅色 / 深色 / 跟随系统、简体中文 / English
  - 托盘：最小化到托盘、关闭到托盘
  - 任务：RDP 模式下开始唤醒可自动启动远端 PC 客户端，结束后可关闭明日方舟
  - 资源更新任务：检查 MaaCore、资源底包、资源覆盖；可自动暂存一项，重启后安装
  - 更新：应用内代理、检查更新、下载核心、前置运行库修复、资源底包、资源覆盖、重启安装
  - 核心来源：自定义核心 / 官方核心（随底包更新）可切换，两套核心共用资源
- 系统托盘：显示窗口、开始任务、停止任务、退出
- 独立设计的界面与图标，不使用 MAA 官方 logo

## MaaCore 目录

自定义 MaaCore 使用 [ksqeib/MaaCoreBuild](https://github.com/ksqeib/MaaCoreBuild/releases/tag/nightly) 的 nightly SDK 发布包（目前没有正式版本），资源和 core 分开。nightly SDK 的 `deps.json` 在包根目录、DLL 在 `bin/`；`deps.json` 会把运行库放在单独的 `MaaCore-runtime-windows-x64-v*.zip` 里，MaaGO 会按 `deps.json` 的 URL/SHA-256 下载并校验。

```
core/                  # 只放 SDK 二进制
├── MaaCore.dll
├── MaaUtils.dll
├── DirectML.dll
├── fastdeploy_ppocr_maa.dll
├── onnxruntime_maa.dll
├── opencv_world4_maa.dll
├── .maago-core-version
└── adb/
    ├── adb.exe
    ├── AdbWinApi.dll
    └── AdbWinUsbApi.dll

base/                  # 官方 MAA 完整包（底包 + 官方核心）
├── MAA.exe
├── MaaCore.dll        # 官方核心，可在设置里切换使用
├── MaaUtils.dll
├── .maago-base-version
└── resource/          # 两套核心共用的资源（底包 + 覆盖）
    ├── version.json
    ├── tasks/
    ├── template/
    ├── onnx/
    └── global/
```

详细说明见 [core-runtime.zh-CN.md](./docs/core-runtime.zh-CN.md)。

从本地 SDK 包重新生成：

```powershell
powershell -ExecutionPolicy Bypass -File .\scripts\install-core.ps1 `
  -Source "D:\path\to\MaaCore-sdk" `
  -AdbSource "D:\path\to\platform-tools" `
  -Version "nightly"
```

从 GitHub 下载：

```powershell
.\scripts\update-core.ps1 -Version nightly
```

查找顺序：`%MAAGO_CORE_DIR%` → `<exe>/core` → `<exe>/../core` → `<cwd>/core`。
一个都没有时，自动安装默认落在 `<exe>/core`（在 `bin/` 下运行的开发构建用上一级 `core/`）。
`MaaCore.dll` 使用 `LOAD_WITH_ALTERED_SEARCH_PATH` 加载，依赖 DLL 会从 `core/` 解析。
两套核心都从 `base/resource/` 加载资源；旧的 `resource/` 和 `core/resource/` 会在启动时自动迁移过去。自定义核心放在 `core/`，官方核心就是 `base/` 里的 `MaaCore.dll`，切换后重启生效。

如果 `core/` 或 `base/` 缺失，程序会在后台自动下载运行环境（release 只发布 `MaaGO.exe`）；下载失败时降级为界面演示模式，并在仪表盘/设置中提示。

## 使用真实核心

1. 确认 `core/MaaCore.dll` 与 `base/resource/version.json` 存在。
2. 在“设置 → 连接”填写模拟器 ADB 地址，例如 `127.0.0.1:16384`；留空时会自动扫描常见模拟器端口，并读取 `adb devices` 的结果。
3. 确认 ADB 可用：`core/adb/adb.exe devices` 能看到设备。
4. 回到仪表盘点击“一键开始”。

> 真实运行会操作游戏。首次测试建议只启用“开始唤醒”或“领取奖励”，确认连接和截图正常后再启用完整队列。

## 连接诊断

“测试连接”已改为逐项诊断，不会只给一个“截图失败”：

1. `MaaCore`：DLL 与 `base/resource/` 是否加载
2. `ADB`：定位 `adb.exe`
3. `ADB 设备`：`adb devices`，必要时先 `adb connect`
4. `MaaCore 连接`：`AsstConnect`
5. `系统信息`：Android 版本、分辨率、DPI、设备 UUID（`adb shell` + `AsstGetUUID`）
6. `截图测试`：`AsstAsyncScreencap` + `AsstGetImage`，保存 PNG 到诊断目录
7. `触控测试`：点击 `(10,10)`，再做一次截图确认界面仍可读

每一步都会显示状态、耗时和具体错误；前置步骤失败时，后续步骤标记为“因上一步未通过而跳过”。

## PC 客户端使用前配置

PC 模式和 ADB 不同：MAA 的模板是按固定 UI 尺寸截取的，而 PC 客户端默认 UI 缩放是 **90%**。如果不改，主页入口、公招、基建等界面会出现大面积模板匹配失败。使用 PC 模式前请先逐项确认：

1. **游戏内 UI 缩放 = 100%**
   - 位置：游戏内 `设置 → 游戏 → UI 缩放`
   - PC 客户端默认是 90%，必须改成 **100%**。这是 PC 识别率最重要的一项。
2. **显示模式：全屏 / 无边框全屏，16:9**
   - 推荐 `1920×1080` 或 `1280×720`。
   - 不要把窗口拉成非 16:9；MaaCore 会拒绝绑定或识别率明显下降。
   - 不要最小化游戏窗口；部分截图方式要求窗口保持渲染。
3. **Windows 显示缩放建议 100%**
   - 至少保证游戏内 UI 缩放是 100%；如果系统 DPI 导致画面被拉伸，也建议临时调到 100%。
4. **鼠标停在游戏窗口中央**
   - PC 客户端会根据鼠标位置产生界面偏转（类似陀螺仪），鼠标偏离中心会导致模板分数下降。
   - MaaGO 的 RDP 模式会在自动点击后、截图前把鼠标移回中央；手动操作时也尽量保持居中。
5. **主题尽量使用默认 / 浅色主题**
   - 未知主题可能没有对应模板，导致主页入口识别失败；如果识别率低，先切回默认主题再试。
6. **管理员权限**
   - 游戏和 MaaGO 都建议以管理员身份运行；否则 Win32 截图/输入可能被 Windows 拒绝。
7. **建议禁用 PRTS 软件光标**
   - PC 客户端自带的光标会进入截图，可能遮住模板；见下一节。
8. **RDP 额外注意**
   - 远端桌面和游戏保持 16:9 全屏，MaaGO 会话保持连接。
   - 不要同时用 mstsc 登录同一个远端会话，否则会接管并断开 MaaGO 的 RDP 连接。
9. **开始唤醒 / 结束动作**
   - “开始唤醒”任务里的“自动启动客户端”开启后，MaaGO 会在 RDP 模式启动远端游戏；需要先在“设置 → 连接 → RDP”填写正确的远端游戏路径。
   - “设置 → 运行 → 完成后动作”当前只支持“关闭明日方舟”；队列结束后会在远端执行关闭。

> 如果改完 UI 缩放 100% 后仍有个别界面失败，再按“PC 模板差异”排查：PC 主界面是鼠标布局，不能直接套用全部 Android 模板。

## PC 客户端辅助：禁用 PRTS 软件光标

PC 客户端会渲染自己的 PRTS 软件光标，在 RDP / `PrintWindow` 截图里可能遮住模板，导致识别失败；掉帧时也可能卡顿。需要时可以停用这个软件光标，让游戏使用 Windows 系统光标。

使用第三方工具 [assfafa/arknights-system-cursor](https://github.com/assfafa/arknights-system-cursor)：

- Release：`v1.0.0`
- 便携包：`ArknightsSystemCursor-v1.0.0-win-portable.zip`
- SHA-256：`9a19aafa58b047b66677bb3789def985df8e9e0b6d5465fb51687d75343577e2`
- 许可证：MIT
- 说明：非鹰角 / MAA 官方工具；只读检查资源包，备份后改名，不修改游戏 EXE、DLL、注册表，也不注入进程。

使用前**完全退出游戏**，然后：

```powershell
$tool = ".\ArknightsSystemCursor-v1.0.0-win-portable\ArknightsSystemCursor.Cli.exe"
$game = "D:\Hypergryph Launcher\games\Arknights"

# 查看状态
& $tool status --game-dir $game --json

# 启用系统光标
& $tool enable --game-dir $game --json

# 需要时恢复游戏光标
& $tool restore --game-dir $game --json
```

也可以直接运行 `ArknightsSystemCursor.exe`，选择 `Arknights.exe` 后点“启用系统指针”。

工具会解码 UnityFS，检查包内是否包含 `dyn/mouse/pc_mouse_mgr.prefab`，因此不依赖固定的匿名文件名；确认后才会把资源改名为 `.system-cursor-disabled-<sha256前缀>`。备份位于：

```text
%LOCALAPPDATA%\ArknightsSystemCursor\installations\
```

注意事项：

- 游戏更新或启动器修复后可能恢复软件光标，重新执行 `enable` 即可。
- 如果游戏出现资源加载错误或指针异常，执行 `restore` 恢复。
- 远端机器访问 GitHub 失败时，可以在本机下载 portable ZIP，再通过局域网 HTTP / 共享传到远端；不要把临时 HTTP 服务暴露到公网。
- 这和 MaaGO 的鼠标归中配合使用：先移除软件光标，再让 RDP 鼠标在截图前回到窗口中央，可以减少“光标遮挡 + 鼠标视差”造成的模板失败。

详细使用说明见 [usage.zh-CN.md](./docs/usage.zh-CN.md) 的 PC / RDP 部分。

## 开发

要求：

- Windows 10/11
- Go 1.25+
- Node.js 20+
- Wails v3 CLI（建议与 `go.mod` 的 `beta.19` 一致）

```bash
go mod tidy
cd frontend && npm install && cd ..
wails3 task build      # 本地构建，输出 bin/MaaGO.exe（无控制台窗口）
wails3 task package    # 正式发布构建（production tag）
wails3 task run        # 从源码运行，控制台显示日志，适合调试
wails3 task dev        # Wails 开发模式
```

构建产物在 `bin/MaaGO.exe`。

> `task build` 生成的 EXE 使用 Windows GUI 子系统；需要看控制台日志时请用 `task run`（或 `go run . --debug`）。

RDP 模式需要一个自定义的 `MaaWin32ControlUnit.dll`（无代理窗口，走本地控制桥；源码工程名为 `MaaRDPControlUnit`，产物名受 MaaCore 硬编码限制）：

```powershell
powershell -ExecutionPolicy Bypass -File .\scripts\build-rdp-controlunit.ps1
powershell -ExecutionPolicy Bypass -File .\scripts\install-rdp-controlunit.ps1 -CoreDir D:\tool\maago\core
```

安装脚本会把官方 DLL 保留为 `MaaWin32ControlUnit.official.dll`；本机 Win32 模式会自动转发到它。

## 数据位置

- 配置：`<程序目录>\config.json`（旧版 `%APPDATA%\MaaGO\config.json` 会自动迁移）
- 启动日志：`%APPDATA%\MaaGO\logs\startup.log`
- 任务日志：`%APPDATA%\MaaGO\logs\run.log`
- 核心日志：`%APPDATA%\MaaGO\logs\core\core-YYYY-MM-DD.log`
  - 按日期自动切换文件，保留最近 14 天
  - 每次真实运行前写入会话分隔符、版本、地址、ADB、任务顺序
  - 官方 Release 的 MaaCore 日志写入 `debug/asst.log`，不是 stdout；程序会同时保留 stdout 管道，并把 asst.log 的新增内容实时镜像到按日期滚动的核心日志
  - 任务失败时追加“最后识别失败”和“失败截图”路径，日志页可直接打开截图目录
- 诊断截图：`%APPDATA%\MaaGO\cache\diagnostics\`
- MaaCore 失败截图：`%APPDATA%\MaaGO\core\debug\interface\`
- 资源目录：`<程序目录>\base\resource\`
- 官方包（底包 + 官方核心）：`<程序目录>\base\`
- 更新暂存：`<程序目录>\.maago-updates\`
- 旧自定义核心备份：`<程序目录>\core.backup\`

> 游戏大版本更新会改动主界面模板，而模板随 MaaCore/资源发布、不随动态数据更新。遇到整队任务无法识别时，请更新到最新的 MaaCore SDK 或完整资源。

## 目录结构

```
.
├── build/                  # Wails 构建配置、图标、Windows 清单
├── core/                   # 自定义 MaaCore SDK 二进制（DLL / adb，不入库）
├── base/                   # 官方 MAA 完整包 + 共用资源（不入库）
├── frontend/
│   └── src/
│       ├── assets/locales/ # zh_CN / en_US
│       ├── components/     # 外壳、表单、日志、开关等
│       ├── data/           # 任务元数据、默认配置
│       ├── pages/          # 仪表盘 / 任务 / 日志 / 设置 / 关于
│       ├── pages/settings/ # 设置分区
│       ├── store/          # AppStore：配置、事件、日志、运行状态
│       └── types/
├── internal/
│   ├── app/                # 暴露给前端的 Wails Service
│   ├── apppath/            # 统一路径
│   ├── config/             # 配置读写、迁移、任务模型
│   ├── connection/         # 模拟器端口检测
│   ├── lifecycle/          # 窗口显示/隐藏、退出状态
│   ├── maa/                # MaaCore C API 绑定、任务参数、ADB 解析
│   ├── notify/             # Windows 系统通知
│   ├── runner/             # 任务队列（真实核心 + 演示降级）
│   ├── scheduler/          # 定时执行
│   ├── tray/               # 系统托盘
│   └── version/
├── scripts/install-core.ps1
├── main.go
└── Taskfile.yml
```

## 暂未实现

- 自动战斗（Copilot）
- 小工具（公招识别、仓库识别、干员识别）
- 完成后动作：当前仅支持结束后关闭明日方舟；锁屏/睡眠/关机等仍未实现
- 自动更新与安装包
