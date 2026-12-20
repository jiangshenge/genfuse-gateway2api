[简体中文](README.md) | **English**

# GenFuse Gateway

**v1.0.0 downloads:** [Windows x64](https://github.com/jiangshenge/genfuse-gateway2api/releases/download/v1.0.0/GenFuse-v1.0.0-Windows-x64.zip) · [Ubuntu x64](https://github.com/jiangshenge/genfuse-gateway2api/releases/download/v1.0.0/GenFuse-v1.0.0-Ubuntu-x64.tar.gz)

GenFuse Gateway is a self-hosted API gateway for Windows and Ubuntu. It gives you one web console for configuring model providers, generating client configuration, and tracking request counts and reported token usage. The gateway keeps upstream API keys on the machine that runs it.

This guide covers **v1.0.0**. Download both installers or view source from the [v1.0.0 release](https://github.com/jiangshenge/genfuse-gateway2api/releases/tag/v1.0.0).

## Quick start

### Windows x64

1. Download the `Windows-x64.zip` asset from the v1.0.0 release and choose **Extract All**.
2. Double-click `Install-GenFuse.cmd` to install for your Windows user and launch the gateway. To run without installing, double-click `Start-GenFuse.cmd` instead.
3. Keep the launcher window open. If the browser does not open automatically, go to `http://127.0.0.1:8787/`.

The installer writes to `%LOCALAPPDATA%\GenFuseGateway`. To update, close the running gateway before launching the new installer.

### Ubuntu x64

Download and extract the `Ubuntu-x64.tar.gz` asset. In the extracted directory, run:

```bash
bash install-jiangshenge.sh --start
```

The installer verifies the bundled binary, installs it for your user, and starts the gateway. It needs no `sudo` and does not update system packages. Open `http://127.0.0.1:8787/` in your browser. To start it again later, run `~/.local/bin/genfuse-gateway --web` (or use your custom `XDG_BIN_HOME` path). To remove the installed binary, stop the gateway and run `bash uninstall-ubuntu.sh` from the extracted directory.

### Manage an Ubuntu server remotely

Keep the gateway running on the server. On your own computer, forward the management port over SSH:

```bash
ssh -N -L 127.0.0.1:8787:127.0.0.1:8787 username@server-address
```

Leave the SSH session open and visit `http://127.0.0.1:8787/` on your computer. Do not expose the management port to the public internet.

### Discover and switch models

On Providers, enter the API key and select Save and load models. Completing OpenRouter authorization also loads its catalog. Search by name or ID and choose a model; there is no ID to enter. An advanced manual field appears only if the upstream list is unavailable or incomplete. Use in Chat opens the web studio with that OpenAI-compatible provider and model; previous messages are not sent to a different provider or model. Images and videos continue to use their existing service settings. Generate client configuration only changes the displayed snippet, not the client's files. A listed model does not necessarily support chat or Responses.

## Connect a local Muse service (v1.0.0)

1. Follow the [muse2api deployment guide](https://github.com/czg86389-hub/muse2api#-极速部署) to run an instance you are authorized to use on the same machine. Bind it to loopback only and verify your account in its own admin panel.
2. In GenFuse, go to **Service Connections → Local Muse Connection** (`服务连接 → 本机 Muse 连接`). Enter the instance's `MUSE2API_KEY`, not your Muse password, and save. This replaces both active upstream connections with `http://127.0.0.1:18610/v1` and stops active LAN sharing. The key stays in memory. Do not share it with clients.
3. Test a short chat before trying images or video. External clients use GenFuse's normal `/v1` base URL and the usual chat, image, and video paths. For image-to-video over the external API, send Muse's JSON `reference_image` field (for example, a data URL), not multipart. The GenFuse workbench handles that format for its own file uploads.

GenFuse does not install muse2api, sign in to Muse, or manage upstream accounts or quotas. Validated with a mock upstream, not a live Muse account.

## Connect a provider or client

Open **Providers** (`供应商`) in the left sidebar. Search by provider name or API address, then choose a tile and enter an API key you are authorized to use. Use **Custom Provider** (`自定义供应商`) for an OpenAI-compatible or Anthropic Messages API not in the list. Then go to **Client Setup** (`客户端接入`) to choose the model and generate a configuration. The layout is inspired by [magpie](https://github.com/yetone/magpie); it does not import magpie subscriptions or plugins.

Provider tiles identify fixed API endpoints, resource-specific addresses, and integrations not implemented. Azure OpenAI, Cloudflare Workers AI, and GPUStack require your own compatible endpoint. A missing models-list endpoint does not imply that inference is unsupported; enter a known model ID manually.

**OpenRouter:** paste an API key, or choose **Generate authorization link** in the provider dialog and open the official OpenRouter page. Review the account, spending limit and expiration there, then paste its one-time authorization code into GenFuse. Completing authorization replaces OpenRouter's saved runtime primary/backup keys and stops active LAN sharing. The key is kept in memory and can be revoked in your OpenRouter dashboard; disconnecting GenFuse does not revoke the OpenRouter key. ChatGPT, Claude and Copilot subscription sign-ins are not supported.

- **Codex CLI** requires a model available through the Responses API. Chat Completions support alone is not enough.
- **Claude Code** uses the Anthropic Messages route when the upstream supports it. **OpenCode** can use an OpenAI-compatible chat route.
- The gateway forwards compatible chat, image, and video requests. Text-to-video and image-to-video use `POST /v1/videos`; the request format depends on the configured upstream. The gateway does not translate between incompatible protocols.

Upstream API keys are not shared with clients. Keys entered in the web console are not retained after a restart. OpenAI API usage is billed separately from ChatGPT subscriptions. GenFuse does not reuse ChatGPT logins or browser cookies, and does not switch accounts to bypass usage limits.

## Share on a local network

The optional LAN sharing mode gives a person on the same local subnet access to a selected API, not to the admin console. Use a separate temporary key, set an expiration and request limit, and provide the session certificate only to the intended person. Do not disable certificate verification. This mode does not provide public or cross-network access.

## License

[MIT](LICENSE)
