# v0.2.71 · Ubuntu 桌面与 Linux 终端支持

[下载最新版](https://api.ciyuanshen.top/downloads/ciyuanshen-config-assistant/latest) 会根据浏览器标识选择 Windows、macOS 或 Linux 安装包。Linux 默认下载 amd64 deb，明确标记为 aarch64 或 arm64 时下载 ARM64 终端脚本。

- Ubuntu 24.04 x86_64 桌面用户可安装 deb，使用图形界面配置 Codex。
- Linux amd64 和 arm64 终端脚本支持检测和安装 Codex CLI、读取模型、备份并恢复配置及登录凭据。
- Linux 配置会切换至词元神服务商并应用所选模型。请用当前用户运行脚本，保留成功提示中的备份编号。

# v0.2.69 · 保留 Codex 账号登录凭据

- 配置 Codex API Key 前自动备份原配置和 `auth.json`，可在“配置备份”中恢复账号登录凭据及原配置。
- Codex 一键配置增加认证切换提醒，配置完成后提示从备份恢复入口。

# v0.2.68 · 一键配置 Key 取消模型限制

- 一键配置新建的 API Key 不再写入模型白名单，模型限制保持关闭并留空，可使用所选分组提供的全部模型。
- 更新创建确认提示与账号配置界面文案。

# v0.2.67 · 修复 macOS Codex 密钥环境变量错误

- Codex 一键配置清除 provider 中错误的 `env_key`，避免把 API Key 当作环境变量名读取。
- API Key 继续写入 Codex `auth.json` 的 `OPENAI_API_KEY` 字段。
- Windows 与 macOS 发布构建串行执行，Go 编译并发限制为 6。

# v0.2.66 · 多客户端模型目录与界面更新

- 为 Gemini CLI、OpenCode、OpenClaw、Hermes、DeepSeek Harness、Pi、MCode、Kimi Code 和 Oh My Pi 增加原生模型目录多选，并允许单独设置默认模型；配置前校验所选模型属于当前 Key。
- 更新 Claude Desktop 客户端名称与 Grok 官方项目入口。
- 刷新桌面工作台样式，改善导航、工具卡片、表单、弹窗、深色模式与窄屏布局。
- Windows 与 macOS 发布构建串行执行，Go 编译并发限制为 6。

# v0.2.65 · DeepSeek Harness Claude / DeepSeek 多模型预设

- DeepSeek Harness 一键配置支持一次加入多个当前 Key 可用模型，并单独选择默认模型。
- 提供 Claude、DeepSeek 快捷预设，自动筛选 Key 实际可用的对应模型；支持全选和清空。
- 按 CC-Switch 最新版核对 Harness 原生 `models` 数组和独立凭据引用写入方式。
- 重新触发跨平台发布构建。

# v0.2.63 · 版本公告与配置方式优化

- 启动发现新版本时显示公告弹窗，正文展示 GitHub Release 中撰写的本次更新内容，用户可稍后提醒或立即更新。
- 账号配置中的已有 Key 与新建 Key 改为左右并列的独立卡片，并标明方法一、方法二；窄屏自动改为纵向布局。

# v0.2.62 · 修复 Windows 中文安装路径与更新目录

- NSIS 打包显式指定 UTF-8，防止中文产品名称、目录和卸载信息变成乱码；安装脚本补充 UTF-8 BOM。
- 手动安装优先复用目标目录中的程序，否则按注册表中的程序文件名查找已有安装位置，兼容历史乱码名称。
- 自动更新明确传入当前安装目录，校验安装退出码；失败时保留安装包并显示日志位置，不再直接重启旧程序。
- 清理指向同一程序路径的旧卸载标识；其他目录中的历史副本保留，不自动删除用户文件。
- 旧版更新器仍使用旧交接逻辑，已出现两份安装的用户建议手动安装本版并选择要保留的目录。Windows 实机迁移待验证。

# v0.2.61 · Antigravity APP 多模型选择

- 一键配置将当前 Key 可用的 Gemini 模型写入 APP 原生网关模型列表，所选模型排在首位；支持手动 Key 和账号创建 Key 两种入口。
- 在 APP 中切换模型后，本地网关按实际选择转发请求，并拒绝未启用的模型。
- 保留 CLI 独立配置；完全退出 APP 后重新一键配置即可刷新模型列表，使用期间保持助手运行。
- 已通过 Go 测试、竞态测试及前端构建；多模型桌面切换仍待实机验收。

# v0.2.60 · 词元神一键配置助手与模型路由优化

- 软件名称统一为“词元神一键配置助手”，更新窗口标题、关于信息、安装器、macOS 显示名称与 Claude Desktop 配置名称；Windows 升级沿用原安装位置及卸载标识，替换旧名称快捷方式。
- Codex 可逐模型设置上下文、图片和并行工具能力；路由期间清除旧的全局上下文覆盖，停止后恢复。
- 补齐新版 Codex 模型目录必填字段，修复客户端读取目录时退出的问题；通过 Codex CLI 0.166.0 本地模拟上游的工具回传测试（思考开启／关闭两种模式）。
- 思考等级改为明确启用后提供 low／medium／high，并实际映射到上游 reasoning_effort；不再统一声明六档支持。
- 正确读取上游思考 Token 用量；未提供时保留 0。
- 统一 Codex／Claude 上游重试，支持 429／503、Retry-After 与请求取消，修复最后一次错误正文提前关闭的问题。
- 本轮不包含协议自动探测、Gemini 原生协议与思考签名回放，真实渠道兼容性仍需实测。

# v0.2.59 · 修正 Antigravity APP 原生 Key 接入

- 根据用户提供脚本中恢复出的启动逻辑，改用 AGY_LLM_GATEWAY_* 原生 genai 网关模式，移除错误的 Google 登录前置要求及 Cloud Code 转发路线。
- 本地随机令牌鉴权，真实 Key 仅驻留助手内存；严格限制模型与生成/计数接口，原样转发 Gemini 请求及 SSE 响应。
- 完全退出 APP 后可重新配置及切换模型；保留 CLI 功能及 APP 工具图标。
- 使用时保持助手运行，下次启动需重新一键配置。此版本不生成持久化快捷方式，不修改 APP 安装或用户设置。
- Go 协议测试、竞态测试及前端构建验证；Windows/macOS 实机对话尚未验收，旧版 APP 可能不支持此模式，不能将进程启动视为对话成功。

# v0.2.58 · 修复 Antigravity APP 检测与代理协议

- APP 检测读取当前代理会话，不再报“不支持的工具”。检测通过仅表示代理及网关可用，不表示 APP 已完成登录或对话。
- 明确 Google 登录为前置条件；APP 启动不再提示已验证接入。
- 修复流式生成被误判为未知路径，修正自定义模型目录标识，补充 Google 官方控制接口转发。
- Google 登录凭据仅发送 Google，词元神 Key 仅发送固定模型网关；拒绝浏览器跨域调用并隐藏网络错误中的密钥。
- 已做模拟协议与竞态测试、前端构建；桌面端完整对话仍待实机验证，APP 接入标为实验性。

# v0.2.57 · 修复 Antigravity APP 模型与分组读取

- 修复 APP 未加入 Gemini 模型筛选规则，导致账号分组、已有 Key 和手动 Key 无法使用。
- APP 已配置模型改为读取当前代理会话的内存 Key；未配置时提供操作提示。
- 保留后端返回的具体分组与模型读取错误，避免统一显示笼统失败提示。
- 新增账号分组、手动 Key、内存 Key 和未配置提示回归测试。

# v0.2.56 · Antigravity APP 与客户端图标

- Antigravity CLI 与 Antigravity APP 分开显示；新增桌面 APP 本地代理配置，支持词元神 Gemini 文本模型。使用时需保持配置助手运行。
- 一键配置弹窗显示对应客户端图标；Antigravity 图标取自 CC-Switch。
- 验证：Go 全量测试、Antigravity Cloud Code 模型目录与 Gemini 请求转换测试、前端生产构建。

# v0.2.55 · 扩展 CC-Switch 工具兼容

- 新增 DeepSeek Harness、Pi Coding Agent、MCode、Kimi Code、Antigravity CLI、Oh My Pi，配置工具总数扩展为 14 个。
- 新工具接入账号已有 Key／自动建 Key、手动 Key、模型读取与切换、配置查看、备份恢复和网关检测。
- DeepSeek Harness 同步 web／desktop 和已初始化的 headless／acp，使用独立凭据引用，保留原生登录记录与其他插件。
- Pi／MCode／Kimi／Oh My Pi 按原生格式配置服务商和默认模型，支持自定义目录及 Oh My Pi 命名 profile。
- Antigravity 先读取原生模型列表并与 Key 权限取交集，再生成私有 profile 和专用启动脚本；配置后请使用助手提示的启动命令，直接运行 agy 仍使用官方登录。
- 发布构建限制 4 CPU，Windows 与 macOS 串行执行。
- 验证：Go 全量与竞态测试、配置和模型切换往返回归、DSH 插件／登录记录保留、敏感信息遮蔽、前端生产构建、Windows 交叉编译。尚未在六种真实客户端中逐一实机验证。

# v0.2.54 · 多客户端并行路由与全新路由中心

- Codex、Claude Code CLI／插件、Claude Desktop 可同时开启模型路由，每端独立端口、令牌、模型、统计与启停。
- 恢复记录按客户端隔离，单独停止不会恢复其他客户端；正常退出逐一恢复，某端恢复失败仍继续处理其他端，兼容旧版共享记录。
- 路由中心重做为三端状态卡片、模型选择区、连接设置区和独立操作栏，适配深色、浅色和窄窗口。
- 切换客户端保留各自当前窗口内的选择；共享账号模型读取，减少重复请求。
- 增加供应商筛选、仅看已选、批量勾选、清空、已选顺序摘要和默认模型下拉选择。
- 补强 Codex 目录写入前的恢复记录及目录恢复失败处理，避免恢复未完成时删除记录。
- 验证：Go 全量竞态测试；三端并行、单端停止、异常恢复、旧版记录和部分恢复失败回归；浏览器模拟三端启停与布局检查。尚未在三款真实客户端中联合实机验证。
- 升级前建议停止旧版路由；升级后在新路由中心分别启动需要的客户端。

# v0.2.53 · 模型名称显示与勾选多模型

- Claude Desktop 模型菜单通过 labelOverride 显示实际模型名，例如 deepseek-v4.1-flash；内部继续使用兼容的 Claude 路由 ID。
- Claude Desktop 支持最多 200 个映射模型，第五个及之后生成独立路由，不再截断为四个；前后端均校验上限。
- Codex、Claude Code CLI／插件、Claude Desktop 的模型选择统一改为复选框，支持搜索且保留已勾选模型及选择顺序。
- 自动 Key／分组选择要求支持全部已选模型，避免只按第一个模型匹配；Desktop 默认模型排在配置首位。
- 修复多 Sonnet 路由下版本别名可能随机命中其他模型的问题。
- 验证：Go 全量竞态测试、前端生产构建、浏览器勾选／搜索／200 项上限与客户端切换测试；未在真实 Claude Desktop 上实机验证。
- 更新后请先停止模型路由，再重新启动配置，并完全退出、重新打开 Claude Desktop。

# v0.2.52 · Claude Desktop 模型映射兼容修复

- 兼容对话历史中的 system／developer 消息，修复本地路由直接返回“Anthropic 消息角色无效”的问题；未知角色会显示具体位置和角色名称。
- 修复流式响应丢失工具调用的问题，保留工具 ID、名称、参数和 tool_use 停止原因，支持工具结果回传后继续对话。
- 调整工具结果与用户文本的顺序，修复连续 assistant 消息混合字符串／内容块时丢失内容的问题。
- 客户端响应保留 Claude 模型别名，并返回上游用量、消息 ID 和 max_tokens 停止原因；转换失败会同步到模型映射页面。
- 启停提示按实际客户端显示，Claude Desktop 会提示完全退出并重新打开。
- 验证：Go 全量竞态测试、系统／开发者消息与工具调用往返回归测试、前端生产构建、Windows 生产代码交叉编译。

# v0.2.51 · Claude Desktop 500 修复

- 修复 Claude Desktop 路由仅转发文本、未转换 Anthropic 内容块导致上游 HTTP 500 的问题。
- 支持文本、图片、工具定义、tool_use/tool_result、停止序列和基础采样参数转换。
- 上游错误响应现在会保留简短错误详情，便于定位模型或请求格式问题。

# v0.2.50 · Claude Desktop 模型映射

- 模型路由页面新增 Claude Desktop 客户端，可选择词元神中的任意对话模型。
- Claude Desktop 配置写入安全的 Sonnet、Opus、Haiku、Fable 角色名称，助手本地路由按选择顺序映射到实际模型和对应 Key 分组。
- 支持 Anthropic Messages 非流式和流式响应，停止路由或助手恢复时自动还原 Claude Desktop profile。
- Claude Code 路由令牌改为独立的本地令牌，避免把上游 Key 暴露给本地代理配置。
- 验证：Go 全量测试、路由模型映射测试、前端生产构建。

# v0.2.43 · 加速倍率与分组提示

- UltraFast 统一显示“8倍推理速度，6倍消耗计费”。
- Fast 统一显示“1.5倍推理速度，2或2.5倍消耗计费”。
- 加速选项下新增提示：部分分组不支持fast和ultrafast模式，以网站的分组描述和使用日志为准。

# v0.2.42 · Fast / Ultrafast 加速选择

- Codex 模型加速可选择不开启、Fast 或 Ultrafast，默认不开启；适用于已有 Key、新建 Key 和手动 Key。
- Fast 提示改为“模型推理速度 x1.5，消耗 x2 或 x2.5”。
- Ultrafast 写入 `service_tier = "ultrafast"`，提示适用于 GPT-6 Astra、GPT-6.1 Sol，两款模型官方 API 单价均为标准价的 6 倍。
- 切换加速方式会替换旧的顶层 `service_tier`，选择不开启会移除该字段。

# v0.2.41 · Fast 加速可选配置

- Codex 配置新增 Fast 加速勾选项，默认不勾选，提示模型速度 x1.5、消耗 x2 或 x2.5；适用于已有 Key、新建 Key 和手动 Key。
- 勾选后写入顶层 `service_tier = "fast"`；未勾选时移除旧配置中的顶层 `service_tier`，避免默认启用加速消耗。
- `[desktop]` 固定写入 `conversationDetailMode = "STEPS_COMMANDS"` 和 `fast_mode = true`。

# v0.2.40 · 两步验证登录修复与 Codex 默认配置

- 修复新版词元神登录返回 `require_verification` 时无法进入两步验证的问题，兼容旧版 `require_2fa`，支持验证器代码和备用码。
- 保存密码后启动助手，如账号需要两步验证，会直接显示验证码输入框；验证码错误时可重试。
- Codex 默认模型更新为 `gpt-6.1-sol`，保留已有配置中的模型选择。
- Codex 一键配置固定中文、`STEPS_PROSE` 对话详情，以及 low、medium、high、xhigh、ultra、max 推理选项。

# v0.2.39 · 清理 Codex 实验配置

- Codex 一键配置不再写入 `context_management.experimental_mode`、`token_budget.enabled` 和 `token_budget.use_history_notes_extension`，并移除界面中的三个对应开关。
- 重新配置时自动清理旧版本留下的三项，支持内联、点号和表格写法；保留已有模型、推理深度、服务等级、网络搜索及其他自定义字段。
- 更新安装后，请再次执行 Codex 一键配置以清理旧文件；写入前仍会备份原配置。
- 验证：Go 全量测试和前端构建；回归测试覆盖旧配置清理、其他字段保留及重复执行。

# v0.2.38 · Codex 分组推荐修复

- Codex 一键配置隐藏 GPT 生图专用分组及对应的已有 Key，模型列表排除 `gpt-image` 等生图模型。
- 新建 Codex Key 时，`auto` 分组优先展示、默认选中并标注“推荐”；账号没有可用的 `auto` 分组时，选择其他可用分组。
- 支持创建 `auto` 分组 Key，模型权限限制为 Codex 可用的对话模型。
- 验证：Go 全量测试、前端构建、代码差异检查通过；回归测试覆盖生图分组及已有 Key 筛选、`auto` 排序和新 Key 创建。

下载：Windows 选择 installer.exe；macOS 选择 Universal DMG，ZIP 为备用。

## 历史版本说明

# v0.2.29 · 全屏启动与 Codex 皮肤广场（预览）

- 助手默认全屏启动，标题栏提供退出全屏/还原按钮。
- 新增独立的 Codex 皮肤广场：六套渐变预设、搜索、收藏、背景图片、强调色、深浅色、透明度、模糊、字号和焦点调节，以及保存、另存、删除、自有 JSON 导入导出。
- 基于 Codex Dream Skin 的 MIT 渲染层，通过本机 CDP 应用皮肤、恢复原界面，不修改官方安装文件或 API 配置。
- 提供 DreamSkin 社区广场及 Studio 入口。社区 ZIP/Safe CSS、网页一键换肤、后台持续注入尚未集成；自有 JSON 与 DreamSkin ZIP 不互通。
- 使用前先保存工作、完全退出 Codex，再从助手启动换肤模式并应用。采用独立桌面配置目录，首次可能需要重新登录。正常退出 Codex 后皮肤不保留，下次需重新应用。
- 验证：Go race 测试、前端构建、Chromium 渲染注入/清理及界面交互测试。当前开发环境为 Linux，未完成 Windows/macOS 官方 Codex 实机启动与渲染验证，换肤作为预览功能发布。

## v0.2.28 配置优化

- 新建 Codex 配置默认使用 gpt-5.6-sol，推理深度默认 medium；保留已有自定义配置值。
- 模型路由首次自动获取时显示提示；切换页面保留列表和选择，不重复请求。
- 新增手动刷新模型和分组，刷新期间已有模型仍可选择；切换账号会重新获取。

## 模型路由说明

- 新增“模型路由”页面：选择词元神 Key、实际模型，一键启动并配置 Codex，可连接支持 Chat Completions 的 Claude、Gemini、Grok、DeepSeek 等模型。
- 同时显示 Codex 兼容别名与实际请求模型，不在本地静默回退模型。支持流式/非流式回复、图片输入、函数与补丁工具及工具结果回传。
- 自动备份原配置，停止或正常退出时恢复；异常退出后可恢复，检测到外部修改时保留修改和备份。上游 Key 只在内存中使用，本地代理只监听回环地址并要求独立令牌认证。
- 兼容新版 Codex 的 additional_tools 工具声明，补齐命名空间和自由文本工具转换。

使用：打开“模型路由” → 读取可用模型 → 选择目标模型 → 一键启动。随后重新打开 Codex、新建对话，使用期间保持助手运行。目标模型需要支持所用的对话/工具能力；模型列表表示访问权限，实际可用性以请求结果为准。

暂不支持内置联网搜索、服务端对话续接、远端压缩和自定义 CODEX_HOME。长对话请新建会话。

验证：Go race 测试、真实 Codex CLI 配合本地模拟上游的工具调用闭环、浏览器交互测试及 Windows 构建通过。真实网关各模型能力仍取决于上游服务。

下载：Windows 选择 installer.exe；Mac 选择 Universal DMG（Intel / Apple Silicon 通用），ZIP 为备用。macOS 未签名/公证，首次打开方式见 README。

设计参考 CC Switch（MIT），路由为独立 Go 实现。
# v0.2.34 · 路由模型与更新体验修复

- 默认窗口改为最大化启动，不遮挡任务栏。
- 首次启动自动检查更新；Windows 更新完成后自动重新打开助手，安装包会先关闭旧进程。
- 自动获取模型和分组前检查词元神登录状态，支持保存凭据后的自动登录续期。
- 模型路由支持按供应商查看并多选模型，同一 Key 可配置多个模型；菜单显示名、Codex 请求模型和实际上游模型保持一致。
- 路由 `/v1/models` 返回全部已配置模型，并根据请求中的模型选择对应上游模型。
- 修复 Codex 模型目录缺少 `supported_reasoning_levels` 导致配置解析失败的问题。
# v0.2.35 · 模型选择界面优化

- 放大“实际使用模型”多选列表，增加可见模型数量、行高和选中状态。
- 显示已选择模型数量与默认模型，按供应商分组浏览更清晰。
# v0.2.36 · 路由模型映射与恢复增强

- 对齐 CC Switch 的 Codex 模型映射语义：映射列表只展示用户选择的模型，留空默认模型时使用映射第一行；填写菜单外模型时仍可直接请求。
- 模型目录标记真实默认模型，Codex 的默认模型、`/model` 菜单和本地路由实际转发模型保持一致。
- 路由恢复记录保存完整多模型映射和默认模型，助手重启后可正确显示并恢复路由状态。
- Claude Code 路由使用同一默认模型，并增加上游 503 自动重试，降低临时供应商不可用导致的失败。

验证：`GOMAXPROCS=4 go test -p 4 ./...`、`npm run build --prefix frontend`、`git diff --check`。
# v0.2.37 · Claude 多模型与 1M 上下文

- Claude Code 路由支持开启 1M 上下文，写入 `CLAUDE_CODE_MAX_CONTEXT_TOKENS` 和 `CLAUDE_CODE_AUTO_COMPACT_WINDOW`。
- Claude 路由支持多个可用模型，并同步到 Sonnet、Opus、Haiku 默认模型映射；请求中的真实模型仍按选择转发。
- 增加默认模型和上下文配置回归测试。

验证：`GOMAXPROCS=4 go test -p 4 ./...`、`npm run build --prefix frontend`、`git diff --check`。
# v0.2.69 · 保留 Codex 账号登录凭据

- 配置 Codex API Key 前自动备份原配置和 `auth.json`，可在“配置备份”中恢复账号登录凭据及原配置。
- Codex 一键配置增加认证切换提醒，配置完成后提示从备份恢复的入口。
