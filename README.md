# 词元神一键配置助手

这是一个 Wails v2 + Go + React/TypeScript 桌面工具，面向 Windows、macOS 和 Ubuntu 桌面用户自动检测本机 AI 客户端，并把词元神网关写入对应配置文件。用户可以登录词元神账号后选择分组并创建受限 API Key，也可以使用已有 API Key；选择工具和模型后，确认备份即可写入最新配置。

## Ubuntu 一键配置 Codex

桌面版面向 Ubuntu 24.04 x86_64。下载 Release 中的 deb 后，在下载目录执行以下命令。通过应用菜单打开“词元神一键配置助手”，选择 Codex、Key 和模型，确认备份后写入。安装包更新可在“版本更新”中打开下载。

```bash
sudo apt install ./ciyuanshen-config-assistant-linux-amd64.deb
```

Ubuntu Server、Debian 和 WSL 的 Linux 终端可使用独立脚本。先用 `uname -m` 确认架构，x86_64 对应 amd64，aarch64 对应 arm64。下载对应脚本到本地后执行，避免通过管道传入脚本。以下以 amd64 为例。

```bash
bash setup-codex-linux-amd64.sh
```

- 使用运行 Codex 的用户操作。缺少 Codex 时，脚本会询问是否用 npm 安装到 `~/.local`。需要 Node.js 和 npm，可用 `sudo apt install nodejs npm` 安装。当前终端找不到新命令时执行 `export PATH="$HOME/.local/bin:$PATH"`。
- 隐藏输入词元神 API Key 后，脚本请求 `https://api.ciyuanshen.top/v1/models`。选择支持 Responses 的模型并输入 y 确认。此检查验证网络、鉴权和模型列表，实际推理能力需在 Codex 中确认。
- Linux 两个入口均使用默认 `~/.codex`，切换到 ciyuanshen 服务商并应用所选模型，保留其他服务商表。自定义 `CODEX_HOME` 暂不支持。写入前会备份 config.toml 和 auth.json，包括原登录凭据。请妥善保存备份并重启 Codex。
- 终端恢复命令为 `bash setup-codex-linux-amd64.sh --restore 备份编号`，编号见成功提示。恢复会覆盖当前两个文件，原先不存在的文件会删除。桌面端也可在“配置备份”中恢复。
- 脚本内含对应架构的静态 Go 程序，运行时使用 Bash、coreutils、sed 和 gzip，无需图形环境。WSL 请在 Linux 内安装并运行 Codex。

### 在 Ubuntu 24.04 amd64 构建

准备 Go 1.22、Node.js 20 和 npm 后，依次执行以下命令。产物在 `build/bin/`，开发版使用 `~dev` Debian 版本后缀。

```bash
sudo apt install build-essential pkg-config libwebkit2gtk-4.1-dev
npm ci --prefix frontend
bash build/linux/package.sh
GOMAXPROCS=6 go test -p 6 ./...
CGO_ENABLED=0 GOMAXPROCS=6 go test -p 6 -tags codexcli -run TestTerminal ./...
```

## 支持的客户端

- Claude Code CLI/插件
- Claude Desktop
- ChatGPT/Codex CLI/Codex插件
- Gemini CLI
- Grok Build
- OpenCode
- OpenClaw
- Hermes Agent
- DeepSeek Harness（DSH）
- Pi Coding Agent
- MCode（MiniMax Code）
- Kimi Code
- Antigravity CLI（agy）
- Antigravity APP（桌面版）
- Oh My Pi（omp）

新增客户端配置格式参考 [CC-Switch](https://github.com/farion1231/cc-switch)，使用独立 Go 实现。DeepSeek Harness 支持 Claude、DeepSeek 快捷模型预设和多模型写入，模型取自当前 Key 的可用列表。

DeepSeek Harness 会同时配置 web、desktop，以及已初始化的 headless/acp profile；SDK profile 保持原生管理。Key 写入 `$DSH_HOME/.credentials.yaml` 的独立 `CIYUANSHEN_DSH_API_KEY` 引用，保留原生登录记录、其他供应商和插件。home 级补丁覆盖 profile 时会拒绝写入并提示具体文件。

Pi、MCode、Kimi Code、Oh My Pi 使用各自原生服务商与默认模型字段，保留其他供应商。支持 `DSH_HOME`、`PI_CODING_AGENT_DIR`、`MINIMAX_DATA_DIR`／`MAVIS_DATA_DIR`、`KIMI_CODE_HOME`，以及 Oh My Pi 的 `PI_CONFIG_DIR`、`OMP_PROFILE`／`PI_PROFILE`；Oh My Pi 的旧 `models.json` 需先由客户端自身迁移。

Antigravity CLI（`agy`）与 Antigravity APP 是两个独立客户端。CLI 需先安装 `agy`；助手会读取 `agy models` 并与 Key 的可用 Gemini 模型取交集，将原生显示名写入私有 profile。配置完成后，按助手提示运行专用启动脚本；直接运行 `agy` 保留官方登录行为。

Antigravity APP 使用原生 API Key 网关模式（`AGY_LLM_GATEWAY_*`，`genai` 协议），无需预先 Google 登录。此模式要求 APP 版本支持这些启动参数，目前尚未完成 Windows/macOS 实机对话验收。配置前请完全退出 APP（包括托盘），由助手启动并保持助手运行；退出助手将关闭网关，下次需重新一键配置。Key 仅保存在助手内存中，APP 使用随机本地令牌；不修改安装目录或用户设置，不创建持久化快捷方式。CLI 与 APP 保留独立配置入口及工具图标。

Claude Desktop 一键配置会从所选 Key 的实际可用模型中写入最多 200 个 Claude 模型到 `inferenceModels`，所选默认模型排在首位；在助手中切换默认模型时会刷新该列表。客户端需要重新启动才能读取新配置。配置助手使用独立的 3P profile ID，避免与 CC-Switch 的 profile 冲突。

配置地址按客户端协议固定为：

- GPT、Grok、Codex 及 OpenAI 兼容工具：`https://api.ciyuanshen.top/v1`
- Claude：`https://api.ciyuanshen.top`
- Gemini CLI：`GOOGLE_GEMINI_BASE_URL=https://api.ciyuanshen.top`，并设置 `GOOGLE_GENAI_API_VERSION=v1`

Gemini 的 Base URL 不能直接写成 `https://api.ciyuanshen.top/v1`，因为 Gemini CLI 会自行拼接 `/v1beta` 路径。

## 配置方式

- 词元神账号模式：支持账号密码与两步验证登录，读取该账号已有的可用 API Key，并按目标工具检测模型后优先推荐；确认后可直接配置。没有合适的已有 Key 时，助手会创建名为“自动配置创建”的 Key，检测成功后自动完成配置。
- 已有 API Key 模式：输入现有 Key 后，助手通过 `/v1/models` 检测该 Key 可用且与目标客户端兼容的模型，再允许完成配置。
- 已配置的工具可以直接重新选择默认模型；助手会读取本机已有 Key 进行验证，无需再次把 Key 输入界面。
- 一键配置在写入并校验成功后会尝试自动重启可安全定位的桌面应用。CLI 和编辑器插件不会被强制关闭，以免中断当前会话；无法安全自动重启时，界面会提示用户手动关闭并重新打开对应工具。

## 安全和恢复

### 模型路由：三个客户端独立并行使用其他模型

路由中心支持 Codex、Claude Code CLI／插件、Claude Desktop 同时运行。顶部卡片切换当前客户端，每端独立保存本次窗口内的模型勾选、Key／分组、默认模型和搜索条件；单独停止仅恢复对应客户端，正常退出助手会逐一恢复全部客户端。恢复记录按客户端隔离，兼容旧版共享记录。页面可查看每端运行状态、请求／失败计数，支持供应商筛选、仅看已选、批量勾选与清空。

侧栏打开“模型路由”，按三个步骤操作：

1. 选择“使用 Codex 当前的词元神 Key”，或粘贴另一个词元神 Key，点击“读取可用模型”。
2. 搜索并选择实际模型。列表来自该 Key 的 `/v1/models` 权限，模型需要支持 Chat Completions；完成代码操作还需要支持工具调用。
3. 选择要接入的客户端。三个客户端均可直接勾选多个模型；Claude Desktop 支持最多 200 个模型，菜单显示所选实际模型名称，再通过本地 Anthropic 路由转发；点击“一键启动并配置客户端”，完全退出并重新打开 Claude Desktop。使用期间保持助手运行。更换模型时先停止，再选择并启动。

Codex 显示 `gpt-5.6-terra` 兼容别名，助手页面同时显示实际目标模型；本地路由发送给词元神的 `model` 始终为所选目标，不会自行回退到其他模型。网关内部的渠道映射仍由网关决定。模型列表验证不代表上游一定可用，实际请求失败会显示 HTTP 状态或协议错误。

本地服务只监听 `127.0.0.1` 的随机端口，使用独立随机令牌认证，不允许浏览器跨域调用。它将 Codex Responses、Claude Code/Claude Desktop Anthropic Messages 请求转换为词元神 `/v1/chat/completions`；Claude Desktop 使用安全 Claude 路由 ID 转发，以 `inferenceModels[].labelOverride` 显示所选实际模型名称；超过四个模型时生成独立的扩展路由 ID。支持流式/非流式文本、图片输入、函数工具、命名空间工具、自由文本工具（包括补丁）以及工具结果回传。目标模型需具备相应能力。当前不支持内置联网搜索、`previous_response_id` 服务端续接、远端压缩等扩展；长对话请新建会话，不支持的输入会明确报错。

Codex 路由的“模型能力设置”可逐个指定上下文长度、图片输入、并行工具调用，以及是否启用 Chat `reasoning_effort`。上下文留空使用兼容值 114688（不是自动探测的模型上限），图片和并行工具沿用默认启用；请根据网关实际能力调整。默认不声明可调思考等级；勾选支持思考后，菜单提供 low／medium／high，并将 Responses 的 `reasoning.effort` 映射到 Chat `reasoning_effort`，请求未指定时使用 medium。不支持的思考等级会明确报错。路由期间暂时移除原配置的全局上下文长度和自动压缩阈值，避免覆盖逐模型设置；停止后随原配置恢复。能力设置保存在路由恢复记录中，不包含上游 Key。

思考 Token 用量读取上游 `completion_tokens_details.reasoning_tokens`；上游不返回时记为 0，不代表模型未进行思考。上游 HTTP 429／503 最多重试两次，支持 `Retry-After` 秒数或 HTTP 日期；要求等待超过 30 秒时直接报告错误，不提前重试。关闭请求会取消重试等待，最终错误响应正文会保留。

本轮仍使用 Chat Completions 上游，没有新增 Gemini 原生协议或思考签名回放；模拟工具调用测试不代表真实 Gemini 渠道已通过多轮验收。

启动时仅临时切换 `~/.codex/config.toml`，保留原文件的完整字节备份，不修改 `auth.json`。上游 Key 仅在内存中使用，写入 Codex 配置的是本机临时令牌。临时配置会关闭联网搜索、请求压缩和部分不兼容的上下文扩展，并取消默认 profile 选择；不要通过命令行 `--profile`/`-c` 再覆盖路由配置。自定义 `CODEX_HOME` 暂不支持一键接管。

点击“停止并恢复配置”或正常退出时恢复原文件；异常退出后重新打开助手，在路由页点击“停止并恢复配置”。如果原配置已被其他程序修改，助手不会覆盖修改，恢复记录仍保存在用户配置目录的 `CiyuanShen/Config Assistant/router-recovery.json`（macOS 位于 `~/Library/Application Support/`，Windows 位于 `%AppData%`）。该 JSON 的 `original` 字段是原文件的 Base64 内容，`installed` 是路由写入的内容。恢复记录可能包含原配置中的凭据，请勿公开分享。路由启用或有待处理恢复记录期间，助手会阻止其他配置写入和备份恢复，避免相互覆盖。

设计参考 [CC Switch](https://github.com/farion1231/cc-switch)（MIT，Jason Young）的本地代理、Responses/Chat 转换和工具兼容处理；本项目使用独立实现的 Go 路由，没有引入其 Rust 运行时。Codex 服务商字段按 [OpenAI 官方配置参考](https://learn.chatgpt.com/docs/config-file/config-reference) 核对。

开发验证：`go test -race ./...` 覆盖协议转换、鉴权、模型转发、流中断、配置恢复和冲突保护。安装了 Codex CLI 时，可用 `CIYUANSHEN_TEST_CODEX_CLI=1 go test -run TestRouterCodexCLIContract -v` 运行真实 CLI 协议测试；仅调用本地模拟上游并使用临时用户目录，不需要真实 Key。

### 通用配置保护

- 用户输入的 API Key、账号会话和账号模式新建的原始 Key 只在当前进程内存中使用，不会保存到助手自己的数据库或浏览器存储。新建 Key 不会经过前端桥接，配置成功后才写入用户选定的客户端配置文件。
- 仓库公开的是接口调用逻辑，不包含用户令牌；发布前不得提交 `.env`、本机 `config.toml`、`auth.json`、日志或构建产物中的敏感内容。服务端仍必须做好鉴权、限流和审计。
- 写入目标客户端配置前会弹出确认，并在用户配置目录创建备份。
- 配置文件使用临时文件 + 原子替换；写入后会再次解析校验，失败时自动回滚。
- 备份页面显示备份目录，支持查看包含的文件、恢复和删除历史备份。
- 配置预览只显示文件路径和变更类型，不显示 API Key；配置查看器默认遮蔽敏感字段，仅在本机用户主动选择后才显示原始值。
- 配置后可对单个或已选工具执行“检测”，同时检查词元神配置字段和 `/v1/models` 网关连接。

## 分组倍率

“分组倍率”页从 `https://api.ciyuanshen.top/api/user/groups` 读取当前公开可见分组及实时基础倍率，并显示月卡 85 折、周卡 9 折后的参考倍率。该页面不读取或修改 NewAPI 数据库。

## Codex 固定模板

以下保留原服务商和模型的策略适用于 Windows 和 macOS，Linux 的切换规则见上文。选择 Codex 时会先备份 `~/.codex/config.toml` 和 `~/.codex/auth.json`。如果已有 `config.toml`，助手会保留用户原来的 provider 名称（可以是 `custom`、`ciyuanshen` 或其他名称），让 `model_provider`、`[model_providers.<名称>]` 和表内 `name` 三处保持一致；遇到旧版本留下的重复 provider 表会在能确认属于当前 provider 时合并，并清理重复字段，同时保留真正无关的 provider 表。对于 `ciyuanshen` provider，`base_url` 会统一修正为 `https://api.ciyuanshen.top/v1`；已有模型、推理强度、注释和其他表段保持不变，缺失字段才按模板补齐。新文件未指定模型时默认使用 `gpt-6.1-sol`、`model_reasoning_effort = "medium"`、实时网络搜索和 `https://api.ciyuanshen.top/v1` Responses 服务商，认证文件写入选定 API Key。

每次配置都会固定写入 `[desktop]` 下的 `localeOverride = "zh-CN"`、`conversationDetailMode = "STEPS_COMMANDS"`、`fast_mode = true` 和 `enabled-reasoning-efforts = [ "low", "medium", "high", "xhigh", "ultra", "max" ]`；已有的其他桌面偏好会保留。配置界面的模型加速可选择不开启、Fast 或 UltraFast，默认不开启。Fast 写入顶层 `service_tier = "fast"`，1.5倍推理速度，2或2.5倍消耗计费；UltraFast 写入 `service_tier = "ultrafast"`，8倍推理速度，6倍消耗计费，适用于 GPT-6 Astra、GPT-6.1 Sol。选择不开启会移除已有的顶层 `service_tier`。部分分组不支持fast和ultrafast模式，以网站的分组描述和使用日志为准。

Codex 一键配置不再写入下列三个选项，并在重新配置时清理旧版本留下的值：

- `context_management = { experimental_mode = true }`
- `token_budget.enabled = true`
- `token_budget.use_history_notes_extension = true`

清理支持内联配置、点号配置和 `[context_management]`、`[token_budget]` 表，保留其他自定义字段。模型、推理强度、服务等级、网络搜索等已有配置仍按原规则保留。配置弹窗已移除对应开关。

## 更新检查

应用启动时会优先读取词元神自建更新源；检测到新版本会显示版本公告弹窗，正文使用 GitHub Release 正文，适合撰写更新内容和提醒公告。用户可以稍后提醒或立即更新，同一版本关闭公告后不再重复弹出。更新会按当前系统选择对应安装包：Windows 选择 NSIS 安装包，macOS 选择 Universal DMG。Windows 支持下载后自动关闭旧进程并安装；macOS 会提供官方 DMG/ZIP 下载地址，首次安装仍需用户在 Finder 中确认打开。

默认更新清单为：

`https://api.ciyuanshen.top/downloads/ciyuanshen-config-assistant/update.json`

静态镜像同步失败或更新清单不可用时，应用会回退 GitHub Releases。用户确认更新后，客户端会优先下载并校验中国优化线路的安装包；连接、响应、读取、保存、大小或 SHA-256 校验失败时，会自动下载并校验同一版本的 GitHub Release 资产。清单格式见 [`update-manifest.example.json`](update-manifest.example.json)。`downloadUrl` 必须是 HTTPS 地址；Windows 只会在用户确认后交接给安装程序，不会在后台静默替换用户的可执行文件。

## 外观皮肤

“外观皮肤”页提供词元神青、动漫人物、樱花、雪山和夜景城市背景，图片随前端安装包内置，不依赖网络。用户也可以选择本地 JPG、PNG 或 WebP 图片，在 16:9 裁剪窗口中调整缩放和焦点后应用；裁剪结果会压缩后保存在本机 WebView 存储中，不会上传到服务器。内置壁纸来源和许可证见 [`frontend/src/assets/themes/SOURCES.md`](frontend/src/assets/themes/SOURCES.md)。

## 客户端安装与更新

助手会单独检查已支持客户端的本机版本与公开发布版本。可通过 npm 安装的 CLI 工具可在应用内执行固定的 npm 安装或更新命令；不支持自动安装的客户端会跳转到官方安装页。打开助手本身不会自动安装、更新客户端或发起多余的版本请求。

## 本地开发

环境要求：Go 1.22、Node.js 18+ 和 npm。

```bash
cd /opt/apps/ciyuanshen-config-assistant
go test ./...
cd frontend
npm ci
npm run build
cd ..
```

浏览器预览仅用于查看界面，不会读取本机配置、安装状态或 API Key；工具连接检测会明确提示需运行桌面安装版。工具与应用版本检查会读取公开发布源并显示实际最新版本：

```bash
cd frontend
npm run dev -- --host 0.0.0.0
```

桌面开发和生产构建需要 Wails CLI：

```bash
go run github.com/wailsapp/wails/v2/cmd/wails@v2.10.2 dev
go run github.com/wailsapp/wails/v2/cmd/wails@v2.10.2 build
```

## Windows 与 macOS 打包

分享给用户的固定下载入口（以后发布新版无需更换链接）：

- 自动识别系统并开始下载：[下载最新版](https://api.ciyuanshen.top/downloads/ciyuanshen-config-assistant/latest)。Mac 浏览器下载 Universal DMG，其他浏览器默认下载 Windows 安装包；判断不准确时使用下面的专用链接。
- [Ubuntu 24.04 amd64 桌面安装包](https://api.ciyuanshen.top/downloads/ciyuanshen-config-assistant/latest/linux.deb)
- Linux 终端脚本 [amd64](https://api.ciyuanshen.top/downloads/ciyuanshen-config-assistant/latest/setup-codex-linux-amd64.sh) / [arm64](https://api.ciyuanshen.top/downloads/ciyuanshen-config-assistant/latest/setup-codex-linux-arm64.sh)
- [Windows 最新安装包](https://api.ciyuanshen.top/downloads/ciyuanshen-config-assistant/latest/windows.exe)
- [macOS 最新 Universal DMG](https://api.ciyuanshen.top/downloads/ciyuanshen-config-assistant/latest/macos.dmg) / [备用 ZIP](https://api.ciyuanshen.top/downloads/ciyuanshen-config-assistant/latest/macos.zip)

同步服务约每 5 分钟检查 GitHub 最新正式 Release，全部安装包下载完并校验 Windows 和 Linux 产物的 SHA-256 后，原子切换 `latest` 软链接；同步失败时继续提供上一个完整版本。固定入口禁止缓存，版本化 `/releases/v.../` 链接仍用于历史版本下载。

仓库中的 [`.github/workflows/windows.yml`](.github/workflows/windows.yml) 是统一的跨平台 Release 流程。推送 `v*` 标签后，它会串行构建 Windows amd64 NSIS 安装包、macOS Universal 应用和 Linux 安装包，并在三端构建成功后一次性上传 GitHub Release。Release 会包含：

- Windows：`*-installer.exe` 和 跨平台 `update.json`。
- Linux：`*-linux-amd64.deb` 和 `setup-codex-linux-{amd64,arm64}.sh`。
- macOS：`*-macos-universal.dmg`（推荐）和 `*-macos-universal.zip`（备用）。Universal 包同时支持 Intel 与 Apple Silicon Mac。

macOS 构建必须在 macOS runner 上执行，不能在 Linux/Windows 主机上交叉打包 Wails 的 Cocoa WebView。工作流使用 `macos-15-intel` runner、Wails `darwin/universal` 目标和系统 `hdiutil` 制作 DMG；应用没有 Apple Developer 签名或公证时，用户首次打开需要在 Finder 中右键应用选择“打开”，或在“系统设置 → 隐私与安全性”中允许。

GitHub Release 用于构建产物归档和更新源故障回退。部署在更新服务器上的 `ciyuanshen-config-assistant-release-sync.timer` 会以低优先级镜像最新 Release 到 `api.ciyuanshen.top`，客户端优先从该静态源下载。Windows 本地构建示例：

```bash
go run github.com/wailsapp/wails/v2/cmd/wails@v2.10.2 build \
  -platform windows/amd64 -nsis \
  -ldflags "-X main.appVersion=0.2.19"
```

macOS 本地构建示例（需要 macOS、Xcode Command Line Tools 和 `hdiutil`）：

```bash
go run github.com/wailsapp/wails/v2/cmd/wails@v2.10.2 build \
  -platform darwin/universal \
  -ldflags "-X main.appVersion=0.2.19"
```

Wails 会先生成 `build/bin/ciyuanshen-config-assistant.app`；发布流程再将它打成 DMG 和 ZIP。Release 标签、`wails.json` 的产品版本和应用内版本号必须保持一致。

## 设计边界

助手只修改用户明确选择的客户端配置，不安装或升级客户端本身，也不修改 NewAPI 服务端。若未来在服务器端部署本项目或更新静态资源，应按项目要求使用 4 个 CPU、低资源方式重建并重启。
