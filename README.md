**简体中文** | [English](README.en.md)

# GenFuse Gateway（合流网关）

**v1.0.0 下载：** [Windows x64](https://github.com/jiangshenge/genfuse-gateway2api/releases/download/v1.0.0/GenFuse-v1.0.0-Windows-x64.zip) · [Ubuntu x64](https://github.com/jiangshenge/genfuse-gateway2api/releases/download/v1.0.0/GenFuse-v1.0.0-Ubuntu-x64.tar.gz)

MIT 许可的独立本地网关，可与 Agent2API 搭配使用。**不内置 Muse 网页登录，也不是 Agent2API 的修改版**。不会读取浏览器 Cookie、复用网页登录或在上游限流/额度耗尽时换账号。网关不转换上游协议；如服务不提供同样的路径、字段和响应格式，需要单独写官方 API 适配器。没有配置的上游返回 503，不返回模拟结果。

界面布局参考 [Agent2API 的公开截图](https://github.com/aimod-cc/Agent2API#-walkthrough--screenshots)，使用 GenFuse 自己的源码与品牌。

## 一个地址，一把网关密钥

客户端的 OpenAI 兼容 base_url：`http://127.0.0.1:8787/v1`。请求带 `Authorization: Bearer <GATEWAY_KEY>`。

| 请求 | 用途 | 上游 |
| --- | --- | --- |
| GET /v1/models | 列出主上游模型，不合并视频模型 | PRIMARY |
| POST /v1/chat/completions | 对话，兼容上游流式响应 | PRIMARY |
| POST /v1/images/generations | 文生图 | PRIMARY |
| POST /v1/videos | 文生视频或图生视频，后者带参考图 | VIDEO |
| GET /v1/videos/{id} | 查询视频任务 | VIDEO |
| GET /v1/videos/{id}/content | 下载视频 | VIDEO |
| GET /healthz | 进程存活检查，不代表上游可用 | 无 |

视频可透传 JSON 或 multipart/form-data；按授权上游文档填写字段。两种视频使用同一个 POST 入口，无需换地址。主上游可配置为你自己的 Agent2API 实例（只配置有权使用的上游），视频直接发送到提供兼容视频 API 的授权服务。上游地址需包含 API 的路径前缀（如 /v1）；优先 HTTPS，本地只接受回环 IP 的 HTTP。网关默认且仅允许监听回环 IP。请勿把它直接暴露到公网。

## 连接本机 Muse（v1.0.0）

1. 按 [muse2api 的部署说明](https://github.com/czg86389-hub/muse2api#-极速部署)，在与 GenFuse 同一台机器上运行你有权使用的实例，让它仅监听本机回环。先在自己的 muse2api 管理页确认账号可用；不要向 GenFuse 填 Muse 网页密码或浏览器凭据。
2. 打开 GenFuse 的「服务连接 → 本机 Muse 连接」，填写 `MUSE2API_KEY`，点「同时保存到主服务和视频服务」。两项会一起切到 `http://127.0.0.1:18610/v1`，现有局域网分享会停止。密钥不写入磁盘；重启后需重新配置。不要将密钥或管理页分享给客户端。
3. 网页支持对话、文生图、文生视频和图生视频。先试一条短对话，确认后再测试生成。第三方客户端仍共用 GenFuse 的 `/v1` 基地址：对话走 `/chat/completions`、文生图走 `/images/generations`、两种视频走 `/videos`。外部 API 保持透传，muse2api 图生视频请发送 JSON 的 `reference_image`（如参考图的 data URL），而不是 multipart。

这是自托管转发入口，不安装或启动 muse2api，不处理 Muse 网页登录，不更改上游账号或额度策略。已用模拟上游验证；未使用真实 Muse 账号生成。

## 添加供应商

打开左侧「供应商」，按供应商、中转、本机等分组浏览，或在右上角搜索名称和 API 地址。点击条目配置 API Key；如果目录中没有对应服务，在右上角选择「自定义供应商」，填写 OpenAI 兼容或 Anthropic Messages API。配置完可进入「客户端接入」选择模型并生成配置。界面参考 [magpie](https://github.com/yetone/magpie)，不导入它的订阅或插件。

「供应商」页会区分可直接填 Key、需要专属 API 地址、暂未接入的条目。Azure OpenAI、Cloudflare Workers AI、GPUStack 等要先填自己的兼容地址，模型和接口以供应商开通的能力为准。部分供应商无标准模型列表，可手动填模型 ID。

**OpenRouter 可授权或填 Key：** 点击 OpenRouter →「生成授权链接」→ 打开官方授权页。确认账号、额度和有效期，将页面显示的一次性授权码填回 GenFuse。成功后将替换 OpenRouter 主备密钥，停止正在运行的局域网分享。密钥仅保存在内存；取消本机连接不会在 OpenRouter 吊销它，需在 OpenRouter 控制台撤销。不会读取网页登录凭据或使用 ChatGPT、Claude、Copilot 等订阅额度。

在供应商页填写 Key 后点击「保存并读取模型」，或完成 OpenRouter 授权。GenFuse 会读取上游模型，按名称或 ID 搜索、选择即可，无需填写模型 ID。只有上游没返回模型或仅返回部分列表时，才显示手填入口。「在对话中使用」会在工作台切换到该 OpenAI 兼容供应商和模型；更换供应商或模型不会发出旧对话记录。图片与视频仍使用原有服务配置。「生成客户端配置」只更新下方提示，不会直接修改 Codex 等客户端。列出的模型不一定支持对话或 Responses。

## 快速安装（v1.0.0）

从 [本版本的发布页](https://github.com/jiangshenge/genfuse-gateway2api/releases/tag/v1.0.0) 下载 [Windows x64 ZIP](https://github.com/jiangshenge/genfuse-gateway2api/releases/download/v1.0.0/GenFuse-v1.0.0-Windows-x64.zip) 或 [Ubuntu x64 TAR.GZ](https://github.com/jiangshenge/genfuse-gateway2api/releases/download/v1.0.0/GenFuse-v1.0.0-Ubuntu-x64.tar.gz)。两种安装包都有同一套中文网页界面。

### Windows x64

1. 下载 ZIP，右键「全部解压」。
2. 想直接用：双击 `Start-GenFuse.cmd`，不需要安装。
3. 想装到固定位置：双击 `Install-GenFuse.cmd`。它把程序和启动脚本复制到当前用户的 `%LOCALAPPDATA%\GenFuseGateway`，然后启动。以后在资源管理器地址栏输入该路径，双击里面的 `Start-GenFuse.cmd`。更新前先关闭原启动窗口，再运行新包的安装脚本。

不需要管理员权限，不修改系统 PATH。关闭启动窗口会停止网关。卸载时关闭网关后删除安装目录即可；联网服务配置和用量文件不在这个目录里。Windows 二进制未签名；可用发布页的 SHA-256 核对原始 ZIP。

### Ubuntu x64

下载并解压 TAR.GZ，进入解压后的目录，运行一条命令：

```bash
bash install-jiangshenge.sh --start
```

脚本校验随包二进制，安装到当前用户的 `~/.local/bin/genfuse-gateway`（如设置了 `XDG_BIN_HOME` 则使用其路径），然后启动网关。不用另下脚本、不用 sudo，也不会更新系统。以后用 `~/.local/bin/genfuse-gateway --web` 启动。不想安装，也可直接运行解压目录里的 `./unified-gateway --web`。

卸载：先停止网关，再从解压目录运行 `bash uninstall-ubuntu.sh`。脚本只移除安装的可执行程序，不清除使用数据；可先加 `--dry-run` 查看删除路径。

### 打开网页

保持程序运行，在浏览器打开 `http://127.0.0.1:8787/`。Windows 通常自动打开；没有弹出时手动输入。Ubuntu 服务器上运行后，从自己的电脑用 SSH 转发管理端口：

```bash
ssh -N -L 127.0.0.1:8787:127.0.0.1:8787 用户名@服务器IP
```

保持 SSH 窗口打开，再在自己电脑浏览器访问同一个网页地址。**不要在公网开放管理端口 8787。** 在「客户端接入」选供应商并填入授权 API Key；安装脚本不会改配置，也不安装模型或自带 API 额度。网页中输入的上游 API Key 只在本次运行期间有效。

## 源码与构建

Go 1.23+，无第三方 Go 依赖。解压源码包后在源码目录运行：

```bash
go test ./...
go vet ./...
CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -trimpath -o unified-gateway .
CGO_ENABLED=0 GOOS=windows GOARCH=amd64 go build -trimpath -o unified-gateway.exe .
```

上游 429 与 Retry-After 原样交给客户端；网关不会因限流或额度耗尽而重试或换号。视频下载不会跟随外部重定向；使用重定向的视频上游需单独适配。不要把上游密钥或网关密钥提交到代码仓库。

## 验证状态

Linux 成品已通过模拟上游联调；Windows x64 成品按发布说明中的验证状态使用。当前未连接真实 Muse。

## 提供商模板

在「服务连接 → 提供商模板」选择内置 OpenAI、DeepSeek 或导入自己的授权 API 模板。点击「配置此服务」只预填地址，不会发请求。确认域名后再填写该服务专用 API Key，并保存。每次运行仅一个主服务和一个视频服务处于配置状态，重启后从环境变量恢复原配置；网页导入的模板与密钥不落盘。

可导入不超过 4 KiB 的 JSON，例如：

```json
{"schema":1,"id":"my-team-api","name":"团队 API","service":"primary","base":"https://api.example.com/v1"}
```

`service` 为 `primary` 或 `video`，`base` 须为授权 HTTPS API 的基地址。禁止在模板里放密钥；模板不允许脚本、Cookie 或附加认证字段。不要给陌生地址填你的现有密钥。主服务新增转发 `POST /v1/responses` 与 `POST /v1/images/edits`，仅在配置的上游支持时可用；视频仍走 `/v1/videos`。

这个模板接口是 GenFuse 独立实现的，不兼容 Agent2API 的 WASM、任务、采集或脚本插件。上游各类插件说明与各自源码见 [Agent2API 插件开发指南](https://github.com/aimod-cc/Agent2API/blob/main/docs/plugin-development.md)。

| Agent2API 功能 | GenFuse v1.0.0 |
| --- | --- |
| 安装插件、添加账号 | 浏览和导入 GenFuse JSON 模板，手动添加 API Key；不是 Agent2API 插件运行时 |
| 模型目录、筛选 | 从主服务刷新并筛选；可手动设模型别名；无跨账号模型组 |
| 统一模型协议 | Chat、Responses、Images 生成与编辑、Videos；不转换 Anthropic Messages |
| 多账号路由、负载均衡、会话粘滞、故障切换 | 已支持同一供应商下主备连接；仅当确认请求未发出时切换。不支持负载均衡或粘滞会话。 |
| 网关密钥 | 单网关 Key；无多 Key 范围、配额和并发策略 |
| 用量报表、定时任务、本地采集 | 已支持本地调用次数和上游回报的 Token 汇总；没有定时任务或外部采集。 |
| 自动检测/修改 Agent 客户端配置 | 未实现；客户端可手动填 Base URL |
| 网页登录复用、自动换账号绕过额度 | 不支持；只调用有权使用的 API |

## 自定义模型（0.4.0-preview.2）

打开「模型管理 → 自定义模型」。输入对外模型名（如 `my-chat`）、现有上游模型 ID 和使用场景，保存后可在工作台下拉提示里选择，也可在外部兼容 API 请求中将 `model` 填成该名称。该映射同时适用于 JSON 和 multipart 请求，继续使用当前配置的主服务或视频服务。它不会下载或训练模型，也不要求上游提供列表接口。工具刷新页面后仍可见，重启进程会清除；上游 `GET /v1/models` 列表仍保持原样。再次保存同名同场景会更新映射。

Windows 和 Ubuntu 安装包均在网页左上角显示同一个程序版本号。

## Agent 客户端接入（v0.4.0-preview.3）

从网页的「客户端接入」保存你自己有权使用的**官方 API Key**。内置 OpenAI、Claude、DeepSeek、Kimi、Gemini、Grok、MiniMax、豆包/火山方舟、智谱 GLM 等。完整预设在「客户端接入」里选择。每家独立配置，可同时连接；不要把网页会员 Cookie 或第三方密钥填进去。内置供应商只转发到对应官方地址。供应商 API Key 和客户端密钥都仅在本次运行期间有效。

1. 选服务商并点击「保存并读取模型」。从上游返回的列表中直接选择；若上游未提供列表，可按官方文档使用备用手填入口。
2. 选客户端和模型。复制生成的配置片段，合并到现有配置里。网页不扫描或覆盖任何客户端文件。
3. 点「查看客户端密钥」，用这把临时密钥连接本地网关。它不同于服务商的密钥，也不同于原 `/v1` 路由使用的 `GATEWAY_KEY`。Codex CLI 和 OpenCode 配置使用环境变量 `GENFUSE_CLIENT_KEY`；在启动客户端的同一个终端里设置。PowerShell 用 `$env:GENFUSE_CLIENT_KEY = "<客户端密钥>"`，Bash 用 `export GENFUSE_CLIENT_KEY='<客户端密钥>'`。不要提交带密钥的配置文件。

| 客户端 | 网关路径 | 要求 |
| --- | --- | --- |
| [Codex CLI](https://developers.openai.com/codex/config-reference/) | `/providers/<id>/v1/responses` | 上游模型实际提供 Responses；不是仅有 Chat Completions 即可。配置使用自定义 HTTP provider，不使用 WebSocket。 |
| [Claude Code](https://code.claude.com/docs/en/llm-gateway) | `/providers/anthropic/v1/messages` | Anthropic 官方 API Key；透传原生 Messages、模型列表及消息 token 计数。 |
| [OpenCode](https://opencode.ai/docs/providers/) | `/providers/<id>/v1/chat/completions` | 新版 OpenCode 的自定义 OpenAI 兼容 provider，上游模型需支持 Chat Completions。 |
| [WorkBuddy](https://cloud.tencent.com/document/product/1831/134445) / 其他兼容客户端 | `/providers/<id>/v1/chat/completions` | 客户端自身须支持自定义 OpenAI 兼容模型。 |

同一个本机地址承载各家独立前缀；前缀决定发往哪一家，不跨提供商切换，也不做协议转换。原 `/v1` 和视频路由保持不变。客户端接入页只生成配置片段，不安装、启动或自动控制任何客户端。已通过模拟上游验证请求和流式透传；具体模型和客户端版本请用自己的 API 账号验证。

## 授权账号池（v0.4.0-preview.4）

打开「客户端接入」，在同一个官方服务商下填入主账号和备用账号各自的 API Key，并勾选你获准把备用账号用于故障切换。手机和电脑用的是同一网页。Windows 与 Ubuntu 的界面和压缩包均标注版本号。

每次仍从主账号开始。仅当网关**拨号失败、未获得连接、请求未发送**时，对小于等于 4 MiB 且长度已知的 JSON 对话/Responses/Messages 请求，及无请求体的模型列表请求，使用备用账号再尝试一次。两把 Key 必须是同一服务商，所以全站网络故障时备用也可能连不上。网关不会因 429、额度用完、凭据拒绝、TLS 验证错误、已发送请求超时或收到服务端响应而换号。图片和视频不切换，也不会重复提交视频任务或切换任务查询用的账号。

只适用于「客户端接入」页面生成的 `/providers/<id>` 路由。原 `/v1` 的服务连接和视频配置不变。网关不保存聊天文本或凭据到磁盘，重启后要重新配置；重新保存服务商时，如果留空备用 Key，会关闭备用。面板重新进入时可看到本次运行的尝试切换次数；次数不是备用成功次数。

## 自定义供应商（v0.4.0-preview.5）

在「供应商 → 自定义供应商」填写名称、唯一 ID、API Base URL 和协议。保存后，供应商会出现在同一个下拉列表中。填入你有权使用的 API Key，再读取模型或手动输入模型 ID，生成客户端配置。新增的供应商使用独立地址 `/providers/custom-<id>/v1`，不会替换内置供应商或默认 `/v1`。

- OpenAI 兼容：按上游实际能力使用 Chat Completions、图片或 Responses。只有确认上游提供 Responses，才勾选 Codex CLI 选项。
- Anthropic Messages：供支持原生 Messages 的客户端使用，如 Claude Code。不做协议转换；专用视频接口仍配置在「服务连接」。
- 可编辑或删除自定义供应商，更换地址或协议会清除该供应商当前的主备密钥。主备密钥的授权与切换规则跟内置供应商相同。
- 供应商资料（名称、ID、地址和协议）默认保存在当前用户的系统配置目录 `GenFuse/custom-providers.json`。主备 API Key 和网关客户端密钥不会写到该文件，重启后需在网页里重新连接。不要在地址中写入 API Key。除本机回环 HTTP（例如 `http://127.0.0.1:11434/v1`）外，请使用 HTTPS。先确认地址可信，再输入 Key；不要将网页面板转发到公网。

## 预设供应商与用量统计（v0.4.0-preview.6）

「供应商」包括 **66 个固定地址预设**（含地区、计划和协议变体，不是 63 家不同公司）。参考 [Magpie 的供应商目录（固定版本）](https://github.com/yetone/magpie/blob/78c398a35add6f539368eaef16a79214dd1b565d/internal/provider/presets.go)，新增 Meta Model API（Muse）、OpenRouter、Groq、Mistral、百炼、阶跃星辰、小米 MiMo、腾讯云、百度千帆、硅基流动、Ollama、LM Studio 等。选定提供者后，使用该服务商签发并获授权的 API Key；本机 Ollama、LM Studio 等未开启认证时可留空。具体模型和接口支持取决于上游。Meta 的预设覆盖相应对话协议；视频仍走「服务连接」中单独配置的原 /v1/videos。

面板底部列出未直接接入的参考预设及原因。需要专属资源地址（如 Azure OpenAI 的兼容 v1 端点）的，若可用普通兼容协议和 API Key，可手动添加。没有导入 Magpie 的登录态、会员授权、专用插件、决定接口或非标准认证。地区、付费 API 与订阅计划不是同一种凭据；配置前请核对官方文档。

「用量统计」显示自本版部署以来经本地网关实际转发的请求数（包括模型列表和视频任务查询）、失败数、已上报输入/输出/总 Token 和用量未上报的生成请求数。授权备用账号重试不会把同一个客户端请求记两次。已配置的默认服务、视频路径和各供应商的独立地址分开统计。不统计绕过网关的流量，不读取账单或配额，也不估算未上报 Token。

支持统计常用 OpenAI Chat Completions、Responses 与 Anthropic Messages 的 JSON 和 SSE 用量；流式上游须回传用量，某些供应商需要客户端设置 stream_options.include_usage。媒体可能按张、时长或供应商自己的单位计价，数据不完整时不会将缺失 Token 填 0。网页模式会在系统配置目录的 GenFuse/usage.json 中保存聚合数字，不记录提示词、响应正文、密钥或请求明细；数据短暂延迟写入，强行结束进程可能丢失最后少量计数。此功能不保证同账单一致。

## 服务器部署与局域网分享（v0.4.0-preview.7）

Ubuntu x64 解压安装包后运行 `./unified-gateway --web`。管理页仍只监听服务器的 `127.0.0.1:8787`。远程管理时，从你的电脑使用 SSH 本地转发：`ssh -N -L 127.0.0.1:8787:127.0.0.1:8787 用户名@服务器地址`，再打开本机的 `http://127.0.0.1:8787/`。不要把管理端口开放到公网。只检查进程可运行时用 `curl http://127.0.0.1:8787/healthz`；返回 ok 不代表上游 API 已连通。

**分享给同一局域网的人：** 先配置上游，再打开左侧「局域网分享」，选服务器或电脑的私有 IPv4、要分享的服务、有效期和调用上限，然后开启。默认关闭；默认使用单独的 8788 端口、30 分钟、20 次。每次只分享一个服务，最多同时处理两个共享请求。对话、图片、视频是各自的分享范围。可在面板查看剩余次数，随时停止；到期、修改上游或退出程序都会停用分享。请求次数不等于金额上限，请另外用上游的预算和配额限制消费。

**给朋友的三样东西：** 面板显示的 HTTPS API Base URL、下载的 `genfuse-lan.pem` 分享证书、独立的分享密钥。只用可信的私聊渠道交付，分别核对证书 SHA-256 指纹；不要发后台地址、客户端密钥或供应商 API Key。分享证书是本次临时、自签名的服务端证书，应用需要支持为服务地址单独指定该证书（不是安装全局根证书，也不要禁用验证）。仅提供 API，没有对外开放后台或独立聊天网页。

用支持 `--cacert` 的 curl 试对话分享的模型列表。在 Bash 中先输入 `read -rsp '分享密钥: ' GENFUSE_SHARE_KEY; echo`，再用面板地址替换示例地址：

```bash
curl --cacert ./genfuse-lan.pem -H "Authorization: Bearer $GENFUSE_SHARE_KEY" https://192.168.1.20:8788/v1/models
unset GENFUSE_SHARE_KEY
```

OpenAI 兼容客户端用面板所示、以 /v1 结尾的地址；Anthropic Messages 客户端使用不带 /v1 的根地址并填分享密钥。视频分享只接收本项目原有的视频提交和任务查询/下载路径。上游仍需要兼容相应协议，本项目不转换请求。

如果同一网段仍连不上，检查 Wi‑Fi 是否启用了客户端隔离，以及服务器或 Windows 是否仅允许同一私有网段访问分享端口。不要关闭防火墙、启用公网端口映射或开放 0.0.0.0。公有云服务器的私有地址通常不在家里的局域网；异地朋友不能直接用这个模式，需要另行安排受控的 VPN 或 SSH 接入。
