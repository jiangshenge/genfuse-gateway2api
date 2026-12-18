# GenFuse Gateway（合流网关）

MIT 许可的独立本地网关，可与 Agent2API 搭配使用。**这不是 Muse 适配器，也不是 Agent2API 的修改版**。不会读取浏览器 Cookie、复用网页登录或在上游限流/额度耗尽时换账号。网关不转换上游协议；如服务不提供同样的路径、字段和响应格式，需要单独写官方 API 适配器。没有配置的上游返回 503，不返回模拟结果。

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

## Ubuntu x86-64

从 GitHub 的 **Releases** 下载 Ubuntu 压缩包和 `SHA256SUMS.txt`，与仓库里的 `install-ubuntu.sh` 放到同一个目录。运行：

```bash
bash install-ubuntu.sh
```

如需在安装前刷新 Ubuntu 的软件包列表，改为运行：

```bash
bash install-ubuntu.sh --update-package-index
```

选项只运行 `apt-get update`，不升级系统或安装系统软件包。需要时会请求 sudo。不要用 sudo 启动整个安装脚本，否则程序会装到 root 的用户目录。

脚本校验压缩包后把程序安装为 `~/.local/bin/genfuse-gateway`。默认安装不需要 sudo。也可以不用脚本，直接解压运行。

解压 `unified-gateway-ubuntu-x86_64.tar.gz`，进入解压后的目录。下例仅演示把已有的本地 Agent2API 当作主上游；用你自己的密钥替换输入。若没有兼容视频服务，可暂不配置 VIDEO。

```bash
export GATEWAY_KEY="$(openssl rand -hex 32)"
export PRIMARY_BASE_URL="http://127.0.0.1:3065/v1"
read -rsp "Agent2API 网关密钥: " PRIMARY_API_KEY; echo
export PRIMARY_API_KEY
# 配置视频时也设置 VIDEO_BASE_URL 和 VIDEO_API_KEY
./unified-gateway
```

同一个终端里的子进程会继承这些环境变量。要在另一个终端测试认证请求，把网关密钥安全地提供给该终端或 API 客户端。

### Ubuntu：打开本地网页

安装后运行 `~/.local/bin/genfuse-gateway --web`；如果是直接解压，运行 `./unified-gateway --web`。此前设置的上游环境变量会作为初始配置，也可以直接在网页里配置。保持程序运行，然后打开 `http://127.0.0.1:8787/`。

如果 Ubuntu 在远程服务器上，先在服务器运行上面的命令，再在自己的电脑用 PowerShell 或终端执行：

```sh
ssh -N -L 127.0.0.1:8787:127.0.0.1:8787 用户名@服务器IP
```

保持 SSH 窗口开着，在自己的电脑浏览器访问 `http://127.0.0.1:8787/`。不要在服务器防火墙放行 8787，无需为 SSH 转发单独申请 HTTPS 证书。

### 卸载 Ubuntu 版

先停止正在运行的网关，然后执行：

```bash
bash uninstall-ubuntu.sh
```

仅删除当前用户的安装程序，保留配置、密钥和其他文件。如果安装时设置了 `XDG_BIN_HOME`，卸载时也需使用同一个值。可先通过 `--dry-run` 查看将删除的路径。

## Windows x64：本地网页
     
1. 在 GitHub Releases 下载 Windows x64 ZIP，右键「全部解压」。
2. 双击 `Start-GenFuse.cmd`（不要在压缩包预览窗口里运行）。未配置 `GATEWAY_KEY` 时，也可以直接双击 `unified-gateway.exe` 打开网页。浏览器会打开 `http://127.0.0.1:8787/`。如果没自动打开就手动输入该地址，保持启动窗口打开。
3. 从左栏打开「服务连接」，用自己的上游 API 地址和官方密钥配置。试 DeepSeek 可以点「使用 DeepSeek 地址」，填密钥并点「保存主服务」，然后打开左侧「对话」发送消息。DeepSeek 预设不提供图片或视频。
4. 文生图需要兼容图片接口的主上游；视频需要另外配置兼容视频 API。文生视频、图生视频都走 `POST /v1/videos`，图生视频使用 multipart 的 `input_reference`。可用任务 ID 查询和下载。若上游使用不同字段或需要额外参数，需另写适配器。

默认只监听本机，网页配置仅在程序运行期间保存在内存中。关闭启动窗口即停止。不会把密钥写进浏览器存储或磁盘。请勿把设置页暴露到公网。在终端用 `Start-GenFuse.cmd --setup` 可切回旧版控制台向导；已设置环境变量的 API 客户端可继续直连。可直接执行 `unified-gateway.exe --web` 打开网页模式。Windows 二进制未签名；可核对压缩包 SHA-256，也可自行编译。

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

## 提供商模板（0.4 预览）

在「服务连接 → 提供商模板」选择内置 OpenAI、DeepSeek 或导入自己的授权 API 模板。点击「配置此服务」只预填地址，不会发请求。确认域名后再填写该服务专用 API Key，并保存。每次运行仅一个主服务和一个视频服务处于配置状态，重启后从环境变量恢复原配置；网页导入的模板与密钥不落盘。

可导入不超过 4 KiB 的 JSON，例如：

```json
{"schema":1,"id":"my-team-api","name":"团队 API","service":"primary","base":"https://api.example.com/v1"}
```

`service` 为 `primary` 或 `video`，`base` 须为授权 HTTPS API 的基地址。禁止在模板里放密钥；模板不允许脚本、Cookie 或附加认证字段。不要给陌生地址填你的现有密钥。主服务新增转发 `POST /v1/responses` 与 `POST /v1/images/edits`，仅在配置的上游支持时可用；视频仍走 `/v1/videos`。

这个模板接口是 GenFuse 独立实现的，不兼容 Agent2API 的 WASM、任务、采集或脚本插件。上游各类插件说明与各自源码见 [Agent2API 插件开发指南](https://github.com/aimod-cc/Agent2API/blob/main/docs/plugin-development.md)。

| Agent2API 功能 | GenFuse 0.4 预览现状 |
| --- | --- |
| 安装插件、添加账号 | 浏览和导入 GenFuse JSON 模板，手动添加 API Key；不是 Agent2API 插件运行时 |
| 模型目录、筛选 | 从主服务刷新并筛选；可手动设模型别名；无跨账号模型组 |
| 统一模型协议 | Chat、Responses、Images 生成与编辑、Videos；不转换 Anthropic Messages |
| 多账号路由、负载均衡、会话粘滞、故障切换 | 未实现 |
| 网关密钥 | 单网关 Key；无多 Key 范围、配额和并发策略 |
| 用量报表、定时任务、本地采集 | 未实现 |
| 自动检测/修改 Agent 客户端配置 | 未实现；客户端可手动填 Base URL |
| 网页登录复用、自动换账号绕过额度 | 不支持；只调用有权使用的 API |

## 自定义模型（0.4.0-preview.2）

打开「模型管理 → 自定义模型」。输入对外模型名（如 `my-chat`）、现有上游模型 ID 和使用场景，保存后可在工作台下拉提示里选择，也可在外部兼容 API 请求中将 `model` 填成该名称。该映射同时适用于 JSON 和 multipart 请求，继续使用当前配置的主服务或视频服务。它不会下载或训练模型，也不要求上游提供列表接口。工具刷新页面后仍可见，重启进程会清除；上游 `GET /v1/models` 列表仍保持原样。再次保存同名同场景会更新映射。

Windows 和 Ubuntu 预览包均在网页左上角显示同一个程序版本号。
