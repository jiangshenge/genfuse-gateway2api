"use strict";
const by = id => document.getElementById(id);
const token = document.querySelector('meta[name="genfuse-panel"]').content;
let history = [];
let chatTarget = "";
let chatEpoch = 0;
let outputURLs = [];
const status = (t, error = false) => {
  const target = document.querySelector("dialog[open] .dialog-status") || by("message");
  target.textContent = t;
  target.classList.toggle("error", error);
};
const codes = {
  invalid_lan_settings: "请选择地址、要分享的服务和正确的时长与次数。",
  lan_address_required: "只能选择当前机器上的私有局域网 IPv4 地址。",
  lan_target_required: "当前没有该服务连接，请先配置上游。",
  lan_port_unavailable: "无法监听这个地址或端口，请换一个端口。",
  lan_already_active: "已有一条分享，先停止它再开启新的。",
  lan_start_failed: "无法生成分享证书或密钥。",
  upstream_not_configured: "还没有连接这个服务。请在上方填入 API 地址和密钥。",
  upstream_unavailable: "无法连接上游服务。请检查地址和网络。",
  invalid_panel_session: "网页会话已失效，请刷新。",
  "missing or invalid upstream key": "请填写有效的 API Key。",
  "invalid upstream base URL": "API 地址格式不正确。",
  "upstream requires HTTPS or loopback HTTP": "API 地址需要用 HTTPS；只允许本机回环地址使用 HTTP。",
  backup_authorization_required: "备用账号要使用不同的 API Key，并确认你有权用于故障切换。",
  invalid_provider_credentials: "请填写服务商的官方 API Key。",
  unsupported_provider_route: "这个服务商不支持所选的 API 协议。",
  invalid_model_alias: "模型名或上游 ID 格式不正确，请使用服务商支持的 ID。",
  model_alias_limit: "自定义模型已达上限。",
  invalid_model_request: "模型请求格式不正确。",
  invalid_provider_template: "模板格式不正确，或包含不支持的字段。",
  invalid_provider_endpoint: "模板必须使用 HTTPS API 地址（默认端口或 443）。",
  provider_already_exists: "已存在相同 ID 的模板。",
  provider_catalog_full: "模板数量已达上限。",
  provider_configuration_mismatch: "模板与配置不匹配，请重新选择。",
  invalid_custom_provider: "检查供应商名称、ID、协议和 API 根地址。地址只接受 HTTPS 或本机回环 HTTP，不能指向网关本身。",
  custom_provider_exists: "这个自定义供应商 ID 已存在。",
  custom_provider_limit: "自定义供应商已达上限。",
  custom_provider_changed: "供应商设置已变更，请刷新后重新保存密钥。",
  custom_provider_save_failed: "无法把供应商配置写入本机，请检查系统配置目录的权限。",
  invalid_provider_authorization: "请输入 OpenRouter 授权页显示的一次性授权码。",
  provider_authorization_expired: "这次授权已过期或已完成，请重新生成链接。",
  provider_authorization_failed: "OpenRouter 未完成授权。请重新生成链接或直接填 API Key。",
  gateway_cannot_use_itself: "不能把网关自己的地址填成上游。"
};
async function api(path, init = {}, kind) {
  const headers = new Headers(init.headers);
  headers.set("X-GenFuse-Panel", token);
  const r = await fetch("/panel" + path, {...init, headers, cache:"no-store", credentials:"omit", redirect:"error"});
  if (r.ok && kind === "video") {
    const mime = (r.headers.get("Content-Type") || "").split(";")[0].trim().toLowerCase();
    if (!["video/mp4","video/webm","video/quicktime","application/octet-stream"].includes(mime)) throw new Error("上游没有返回可下载的视频文件。请确认任务已完成。");
    return new Blob([await r.blob()], {type: mime === "video/webm" ? "video/webm" : mime === "application/octet-stream" ? "" : mime});
  }
  const d = await r.json().catch(() => null);
  if (!r.ok) {
    const info = d?.error?.message || (typeof d?.error === "string" ? d.error : "");
    throw new Error(codes[d?.error?.code] || codes[info] || ("HTTP " + r.status + (info ? "：" + String(info).slice(0,400) : "")));
  }
  if (!d) throw new Error("上游没有返回预期的 JSON。");
  return d;
}
const json = data => ({method:"POST", headers:{"Content-Type":"application/json"}, body:JSON.stringify(data)});
let musePrimary = false;
let museVideo = false;
const showConnections = cfg => {
  musePrimary = cfg.musePrimary === true;
  museVideo = cfg.museVideo === true;
  by("muse-state").textContent = musePrimary && museVideo ? "两项已配置（未验证上游）" :
    musePrimary || museVideo ? "仅一项指向本机 Muse" : "未配置";
  let count = 0;
  for (const key of ["primary","video"]) {
    const value = cfg[key] ? "已配置" : "未配置";
    if (cfg[key]) count++;
    by(key + "-card").textContent = value;
    by(key + "-pill").textContent = value;
    by(key + "-pill").classList.toggle("good", cfg[key]);
  }
  by("connections").textContent = count + " / 2 已配置";
  by("connection-summary").textContent = count + " 个服务已配置";
  by("connection-summary").classList.toggle("good",count > 0);
};
const run = async (button, task) => {
  button.disabled = true;
  try { await task(); } catch (e) { status(e.message || "请求失败。", true); }
  finally { button.disabled = false; }
};
function resetOutput(target = resultId()) {
  if (target === "job-output") {
    for (const url of outputURLs) URL.revokeObjectURL(url);
    outputURLs = [];
  }
  by(target).replaceChildren();
}
function output(label, value, target = resultId()) {
  const title = document.createElement("strong");
  const p = document.createElement("pre");
  title.textContent = label;
  p.textContent = value;
  by(target).append(title, p);
}
function showImages(data, target) {
  let shown = 0;
  for (const item of Array.isArray(data?.data) ? data.data.slice(0, 8) : []) {
    let src;
    if (typeof item?.b64_json === "string" && /^[A-Za-z0-9+/]+={0,2}$/.test(item.b64_json)) {
      const mime = item.b64_json.startsWith("/9j/") ? "jpeg" : /^UklGR.{6}XRUJQ/.test(item.b64_json) ? "webp" : "png";
      src = "data:image/" + mime + ";base64," + item.b64_json;
    }
    else {
      try { const u = new URL(item?.url); if (u.protocol === "https:" && !u.username && !u.password) src = u.href; } catch {}
    }
    if (!src) continue;
    const img = document.createElement("img");
    img.alt = "生成的图片";
    img.src = src;
    by(target).append(img);
    shown++;
  }
  if (!shown) output("图片服务返回", JSON.stringify(data, null, 2), target);
}
const names = {providers:"供应商",overview:"运行概览",connections:"服务连接",agents:"客户端接入",lan:"局域网分享",usage:"用量统计",models:"模型管理",chat:"对话",image:"文生图",video:"视频生成",jobs:"视频任务",help:"使用说明"};
const hints = {chat:"发送消息并继续追问。",image:"用文字描述你想生成的图片。",video:"选择文生视频或图生视频。生成后可以查询和下载。"};
const resultId = (mode = by("mode").value) => "result-" + (mode === "i2v" ? "video" : mode);
const modelByMode = {};
let previous = "";
let preferredChat = "";
let queuedChat = null;
let preferredModel = null;
let aliasRows = [];
function modelOptions() {
  const mode = by("mode").value;
  const kind = mode === "i2v" ? "video" : mode;
  const id = mode === "chat" ? by("chat-provider").value : "";
  const ids = id ? (providerModels.get(id)?.items || []).map(m => m.id) : kind === "video" ? [] : (modelCatalog || []);
  const options = [...new Set([...(id ? [] : aliasRows.filter(x => x.kind === kind).map(x => x.alias)), ...ids])];
  by("model-ids").replaceChildren(...options.map(id => new Option(id, id)));
  const chatModels = id ? (providerModels.get(id)?.items || []) : [];
  const choice = by("chat-model-choice");
  choice.replaceChildren(new Option("选择模型…", ""), ...chatModels.map(m=>new Option(m.name || m.id,m.id)));
  by("chat-model-choice-label").hidden = !chatModels.length;
  choice.value = chatModels.some(m=>m.id===by("model").value) ? by("model").value : "";
  by("chat-provider-label").hidden = by("chat-provider-note").hidden = mode !== "chat";
  by("list").textContent = id ? "读取此供应商模型" : "读取主服务模型";
  by("list").hidden = !["chat","image"].includes(mode);
  by("clear").hidden = mode !== "chat";
  by("ref-label").hidden = mode !== "i2v";
  by("ref-file").required = mode === "i2v";
  by("model").placeholder = mode === "chat" ? (musePrimary ? "例如 muse-spark" : "例如 deepseek-chat") : "填写上游支持的模型 ID";
}
function page() {
  const hash = location.hash.slice(1);
  const route = Object.hasOwn(names, hash) ? hash : "overview";
  const view = Object.hasOwn(hints, route) ? "studio" : route;
  by("crumb").textContent = names[route];
  by("provider-tools").hidden = route !== "providers";
  by("connection-summary").hidden = route === "providers";
  document.body.dataset.view = route;
  if (route === "providers" && previous !== route) window.scrollTo(0, 0);
  if (route !== previous) for (const dlg of document.querySelectorAll("dialog[open]")) dlg.close();
  for (const el of document.querySelectorAll("[data-page]")) el.hidden = el.dataset.page !== view;
  for (const el of document.querySelectorAll("[data-nav]")) {
    if (el.dataset.nav === route) el.setAttribute("aria-current", "page");
    else el.removeAttribute("aria-current");
  }
  if (view === "studio") {
    by("studio-title").textContent = names[route];
    by("studio-blurb").textContent = hints[route];
    by("mode-label").hidden = route !== "video";
    for (const opt of by("mode").options) opt.hidden = route === "video" && !["video","i2v"].includes(opt.value);
    by("jump-jobs").hidden = route !== "video";
    if (route !== previous) {
      modelByMode[by("mode").value] = by("model").value;
      const mode = route === "video" && ["video","i2v"].includes(by("mode").value) ? by("mode").value : route;
      by("mode").value = mode;
      const museModel = mode === "chat" && musePrimary ? "muse-spark" : mode === "image" && musePrimary ? "muse-image" :
        (mode === "video" || mode === "i2v") && museVideo ? "muse-video" : "";
      by("model").value = (route === "chat" && preferredChat) || modelByMode[mode] || museModel;
      if (route === "chat" && preferredChat) {
        by("chat-provider").value = "";
        preferredChat = "";
      }
    }
    if (route === "chat" && queuedChat) {
      by("chat-provider").value = queuedChat.id;
      by("model").value = queuedChat.model;
      queuedChat = null;
    }
    if (preferredModel?.kind === route) {
      if (route === "chat") by("chat-provider").value = "";
      by("model").value = preferredModel.alias;
      preferredModel = null;
    }
    for (const el of document.querySelectorAll("[data-result]")) el.hidden = el.id !== resultId();
    modelOptions();
  }
  if (route !== "agents") hideAgentKey();
  if (["providers","agents"].includes(route) && previous !== route) refreshOfficialConnections();
  if (route === "providers" && previous !== route) void refreshProviderReferences();
  if (route === "chat" && previous !== route && !officialConnections.length) void refreshOfficialConnections();
  if (route === "usage" && previous !== "usage") void loadUsage();
  if (route === "lan" && previous !== "lan") void refreshLan();
  if (route !== "lan" && previous === "lan") forgetLanKey();
  previous = route;
}
window.addEventListener("hashchange", page);
by("base-address").textContent = location.origin + "/v1";
const themeKey = "genfuse-theme";
function theme(value) {
  if (!["system","light","dark"].includes(value)) value = "system";
  document.documentElement.dataset.theme = value;
  for (const btn of document.querySelectorAll("[data-theme-choice]")) btn.setAttribute("aria-pressed", btn.dataset.themeChoice === value);
}
let savedTheme = "system";
try { savedTheme = localStorage.getItem(themeKey) || savedTheme; } catch {}
theme(savedTheme);
for (const btn of document.querySelectorAll("[data-theme-choice]")) btn.addEventListener("click", () => {
  theme(btn.dataset.themeChoice);
  try { localStorage.setItem(themeKey, btn.dataset.themeChoice); } catch {}
});
function showConfig(service) {
  for (const btn of document.querySelectorAll("[data-config]")) {
    const on = service === btn.dataset.config;
    btn.setAttribute("aria-expanded", on);
    by("config-" + btn.dataset.config).hidden = !on;
  }
}
for (const btn of document.querySelectorAll("[data-config]")) btn.addEventListener("click", () => {
  const service = btn.dataset.config;
  const on = btn.getAttribute("aria-expanded") !== "true";
  showConfig(on ? service : "");
  if (on) by("config-" + service).elements.base.focus();
});
for (const b of document.querySelectorAll(".close-config")) b.addEventListener("click", () => {
  const service = b.closest("form").dataset.service;
  showConfig("");
  document.querySelector('[data-config="' + service + '"]').focus();
});
by("mode").addEventListener("change", () => { modelOptions(); });
function resetChatHistory() {
  chatEpoch++;
  chatTarget = "";
  history = [];
  resetOutput("result-chat");
}
by("clear").addEventListener("click", () => { resetChatHistory(); status("对话已清空。"); });
for (const form of document.querySelectorAll("form.config")) {
  form.elements.base.addEventListener("input", () => { delete form.dataset.provider; });
  const preset = form.querySelector(".preset");
  if (preset) preset.addEventListener("click", () => {
    form.elements.base.value = "https://api.deepseek.com";
    form.dataset.provider = "deepseek";
    form.elements.key.value = "";
    preferredChat = "deepseek-chat";
    form.elements.key.focus();
  });
  form.addEventListener("submit", e => {
    e.preventDefault();
    void run(e.submitter || form.querySelector("button"), async () => {
      const cfg = await api("/settings", json({service:form.dataset.service, base:form.elements.base.value, key:form.elements.key.value, provider:form.dataset.provider || ""}));
      form.elements.key.value = "";
      if (form.dataset.service === "primary") { history = []; resetOutput("result-chat"); modelRows(null); by("model-ids").replaceChildren(); }
      showConnections(cfg);
      status("配置已应用。可以发送请求测试模型。");
    });
  });
  const disconnect = form.querySelector(".disconnect");
  disconnect.addEventListener("click", () => void run(disconnect, async () => {
    const cfg = await api("/settings", json({service:form.dataset.service, base:"", key:""}));
    form.reset();
    delete form.dataset.provider;
    if (form.dataset.service === "primary") { history = []; resetOutput("result-chat"); modelRows(null); by("model-ids").replaceChildren(); }
    showConnections(cfg);
    status("已断开该服务。");
  }));
}
by("muse-connect").addEventListener("submit", e => {
  e.preventDefault();
  const form = e.currentTarget;
  void run(e.submitter || form.querySelector("button"), async () => {
    const cfg = await api("/settings", json({service:"muse-local", key:form.elements.musekey.value}));
    form.reset();
    for (const service of ["primary","video"]) {
      const serviceForm = by("config-" + service);
      serviceForm.reset();
      delete serviceForm.dataset.provider;
    }
    showConfig("");
    history = [];
    resetOutput("result-chat");
    modelRows(null);
    by("model-ids").replaceChildren();
    by("job-id").value = "";
    resetOutput("job-output");
    preferredChat = "";
    for (const mode of Object.keys(modelByMode)) delete modelByMode[mode];
    by("model").value = "";
    showConnections(cfg);
    status("已保存 Muse 配置。先试一次短对话，确认上游可用。");
  });
});
async function loadProviders() {
  const list = await api("/providers");
  templateProviders = list;
  renderProviderCatalog();
  const tbody = by("providers");
  tbody.replaceChildren();
  for (const provider of list) {
    const row = tbody.insertRow();
    for (const value of [provider.name, provider.service === "primary" ? "主服务" : "视频服务", provider.base]) {
      row.insertCell().textContent = value;
    }
    const btn = document.createElement("button");
    btn.type = "button";
    btn.className = "secondary";
    btn.textContent = "配置此服务";
    row.insertCell().append(btn);
    btn.addEventListener("click", () => useServiceTemplate(provider));
  }
}
function useServiceTemplate(provider) {
  if (location.hash !== "#connections") {
    window.addEventListener("hashchange", () => useServiceTemplate(provider), {once:true});
    location.hash = "connections";
    return;
  }
  const form = by("config-" + provider.service);
  showConfig(provider.service);
  form.elements.base.value = provider.base;
  form.elements.key.value = "";
  form.dataset.provider = provider.id;
  form.elements.key.focus();
  status("请确认 API 地址，再输入此服务的 API Key。");
}
by("provider-import").addEventListener("submit", e => {
  e.preventDefault();
  void run(e.submitter || by("provider-import").querySelector("button"), async () => {
    const file = by("provider-file").files[0];
    if (!file || file.size > 4096) throw new Error("请选择 4 KB 以内的 JSON 模板。");
    await api("/providers", {method:"POST", headers:{"Content-Type":"application/json"}, body:await file.text()});
    by("provider-import").reset();
    await loadProviders();
    by("import-dialog").close();
    status("模板已导入，可在目录中选择并单独填写 API Key。");
  });
});
let templateProviders = [];
loadProviders().catch(() => {
  by("providers").querySelector("td").textContent = "模板读取失败，请刷新页面。";
});
let officialConnections = [];
const providerSelect = by("agent-provider");
const providerForm = by("agent-provider-form");
const agentSecret = by("agent-client-secret");
const pickedProvider = () => officialConnections.find(x => x.id === providerSelect.value);
const providerModels = new Map();
const providerPicks = new Map();
const modelPattern = /^[A-Za-z0-9][A-Za-z0-9_.:/@+-]{0,179}$/;
function renderModelChoices() {
  const p = pickedProvider(), id = p?.id;
  const state = providerModels.get(id);
  const items = state?.items || [];
  const q = by("provider-model-filter").value.trim().toLowerCase();
  const matches = items.filter(x => (x.id + " " + x.name).toLowerCase().includes(q));
  const select = by("provider-model-choices");
  const model = providerPicks.get(id) || "";
  select.replaceChildren(new Option(q && !matches.length ? "没有匹配项" : "选择上游返回的模型…", ""),
    ...matches.map(m => new Option(m.name && m.name !== m.id ? m.name + " · " + m.id : m.id, m.id)));
  select.value = matches.some(m => m.id === model) ? model : "";
  by("provider-model-picker").hidden = !p?.connected;
  by("provider-model-filter-label").hidden = by("provider-model-choices-label").hidden = !items.length;
  by("provider-model-state").textContent = state?.label || "正在读取上游模型…";
  const fallback = by("provider-model-fallback");
  fallback.hidden = !p?.connected || !state || state.loading || (items.length > 0 && !state.partial);
  if (fallback.hidden) fallback.open = false;
  by("provider-model-id").value = model;
  by("provider-use-client").disabled = !p?.connected || !modelPattern.test(model);
  by("provider-use-chat").disabled = by("provider-use-client").disabled || p?.protocol !== "openai";
  by("provider-use-chat").title = p?.protocol === "anthropic" ? "原生 Anthropic 供应商请使用支持 Messages 的客户端" : "";
}
function updateModelViews(id) {
  if (providerSelect.value === id) {
    renderModelChoices();
    agentSnippet();
  }
  if (by("mode").value === "chat" && by("chat-provider").value === id) modelOptions();
}
function rememberModel(id, model) {
  if (id) providerPicks.set(id, model);
  updateModelViews(id);
}
function refreshChatProviders(data) {
  const select = by("chat-provider"), before = select.value;
  select.replaceChildren(new Option("主服务", ""), ...data.filter(p=>p.connected && p.protocol==="openai").map(p=>new Option(p.name,p.id)));
  select.value = data.some(p=>p.id===before && p.connected && p.protocol==="openai") ? before : "";
  if (before && select.value !== before) {
    resetChatHistory();
    if (by("mode").value === "chat") by("model").value = "";
  }
  if (by("mode").value === "chat") modelOptions();
}
function chooseChatProvider(id, model) {
  const select = by("chat-provider");
  if (!Array.from(select.options).some(o=>o.value===id)) return;
  if (select.value !== id || by("model").value !== model) resetChatHistory();
  select.value = id;
  modelByMode.chat = model;
  if (by("mode").value === "chat") by("model").value = model;
  // The studio restores modelByMode on navigation; override that restoration explicitly.
  if (location.hash !== "#chat") {
    queuedChat = {id, model};
    location.hash = "chat";
  } else modelOptions();
}
by("chat-provider").addEventListener("change", () => {
  const id = by("chat-provider").value;
  chooseChatProvider(id, providerPicks.get(id) || "");
  resetChatHistory();
  if (id && !providerModels.has(id)) void fetchProviderModels(id);
});
by("chat-model-choice").addEventListener("change", e=>{
  if (e.target.value) {
    chooseChatProvider(by("chat-provider").value,e.target.value);
    rememberModel(by("chat-provider").value,e.target.value);
  }
});
by("model").addEventListener("input",()=>{
  const chooser = by("chat-model-choice");
  chooser.value = Array.from(chooser.options).some(o=>o.value===by("model").value) ? by("model").value : "";
});
by("provider-model-filter").addEventListener("input", renderModelChoices);
by("provider-model-choices").addEventListener("change", e => {
  if (e.target.value) rememberModel(providerSelect.value, e.target.value);
});
by("provider-model-id").addEventListener("input", e => rememberModel(providerSelect.value, e.target.value));
by("provider-model-id").addEventListener("keydown", e => { if (e.key === "Enter") e.preventDefault(); });
by("provider-model-filter").addEventListener("keydown", e => { if (e.key === "Enter") e.preventDefault(); });
by("provider-use-client").addEventListener("click", () => {
  if (by("provider-dialog").open) closeProviderDialog();
  location.hash = "agents";
  if (location.hash === "#agents") by("agent-client").focus();
  else window.addEventListener("hashchange",()=>by("agent-client").focus(),{once:true});
});
by("provider-use-chat").addEventListener("click", () => {
  const id = providerSelect.value, model = providerPicks.get(id);
  if (!modelPattern.test(model || "")) return;
  if (by("provider-dialog").open) closeProviderDialog();
  chooseChatProvider(id, model);
});
let revealEpoch = 0;
function hideAgentKey() {
  revealEpoch++;
  agentSecret.value = "";
  by("agent-client-secret-label").hidden = true;
  by("agent-reveal").setAttribute("aria-expanded","false");
  by("agent-reveal").textContent = "查看客户端密钥";
}
function agentSnippet() {
  const selected = pickedProvider();
  const usage = by("agent-usage");
  const snippet = by("agent-snippet");
  if (!selected) { snippet.value = ""; return; }
  const model = (providerPicks.get(selected.id) || "").trim();
  by("agent-selected-model").textContent = model || "请在上方选择";
  const origin = location.origin + "/providers/" + selected.id;
  const endpoint = origin + "/v1";
  const client = by("agent-client").value;
  snippet.value = "";
  if (client === "claude" && selected.protocol !== "anthropic") {
    usage.textContent = "Claude Code 用 Anthropic Messages。请选择 Anthropic Messages 供应商；不把 Chat Completions 自动转换成 Messages。";
    return;
  }
  if (client === "codex" && !(selected.protocol === "openai" && selected.responses)) {
    usage.textContent = "Codex CLI 需要 Responses。请选择明确支持 Responses 的供应商和模型。";
    return;
  }
  if (selected.protocol === "anthropic" && client !== "claude") {
    usage.textContent = "这组 Anthropic 配置使用原生 Messages，请切换到 Claude Code。";
    return;
  }
  if (!model || !/^[A-Za-z0-9][A-Za-z0-9_.:/@+-]{0,179}$/.test(model)) {
    usage.textContent = "先在上方连接供应商，并从上游模型列表中选择。";
    return;
  }
  if (client === "codex") {
    usage.textContent = "合并到 Codex CLI 的 config.toml，并在启动它的终端设置 GENFUSE_CLIENT_KEY。模型必须支持 Responses；此配置不使用 Codex 订阅登录态。";
    snippet.value = 'model_provider = "genfuse"\nmodel = ' + JSON.stringify(model) +
      '\n\n[model_providers.genfuse]\nname = "GenFuse"\nbase_url = ' + JSON.stringify(endpoint) +
      '\nenv_key = "GENFUSE_CLIENT_KEY"\nwire_api = "responses"';
  } else if (client === "claude") {
    usage.textContent = "在 Claude Code 的 settings.json 中合并 env 字段。仅在本机将占位符换成客户端密钥，不要提交到仓库。";
    snippet.value = JSON.stringify({env:{ANTHROPIC_BASE_URL:origin,ANTHROPIC_AUTH_TOKEN:"替换为 GenFuse 客户端密钥",ANTHROPIC_MODEL:model}},null,2);
  } else if (client === "opencode") {
    usage.textContent = "合并到新版 OpenCode 的 opencode.json，再在启动它的终端设置 GENFUSE_CLIENT_KEY。不要覆盖原有文件。";
    snippet.value = JSON.stringify({$schema:"https://opencode.ai/config.json",providers:{
      genfuse:{name:"GenFuse",env:["GENFUSE_CLIENT_KEY"],package:"@opencode/ai/providers/openai-compatible",settings:{baseURL:endpoint},models:{[model]:{name:model}}}},
      model:"genfuse/"+model},null,2);
  } else {
    usage.textContent = client === "workbuddy" ? "在支持自定义模型的 WorkBuddy 版本中，打开设置 → 模型，选择自定义 OpenAI 兼容服务。API Key 用这里的客户端密钥。" : "在应用里选择 OpenAI 兼容接口，分别填写 Base URL、客户端密钥和模型 ID。";
    snippet.value = "Base URL: "+endpoint+"\nAPI Key: GenFuse 客户端密钥（点上方按钮查看）\nModel ID: "+model;
  }
}
function renderAgentProvider() {
  const current = pickedProvider();
  if (!current) return;
  by("agent-upstream").textContent = current.base;
  const docs = by("agent-provider-docs");
  docs.hidden = !current.docs;
  if (current.docs) docs.href = current.docs; else docs.removeAttribute("href");
  by("custom-edit").hidden = by("custom-delete").hidden = !current.custom;
  by("agent-provider-status").textContent = current.connected ? "已配置（尚未验证连通性）" : "未配置";
  by("agent-provider-key").required = !current.optionalKey;
  by("agent-main-key-label").textContent = current.optionalKey ? "本地服务 API Key（未开启认证可留空）" : "主账号 API Key";
  by("provider-test").disabled = !current.connected;
  by("openrouter-oauth").hidden = current.id !== "openrouter";
  by("agent-disconnect").disabled = !current.connected;
  by("agent-pool-status").textContent = current.backup ? "已配置备用 · 本次运行尝试切换 " + current.switches + " 次" : "未配置备用账号。";
  renderModelChoices();
  agentSnippet();
}
function showOfficialConnections(data) {
  const before = providerSelect.value;
  for (const p of officialConnections) {
    const next = data.find(x=>x.id===p.id);
    if (!next || !next.connected || next.base !== p.base || next.protocol !== p.protocol) {
      providerModels.delete(p.id);
      if (!next || next.base !== p.base || next.protocol !== p.protocol) providerPicks.delete(p.id);
    }
  }
  officialConnections = data;
  refreshChatProviders(data);
  const groups = [false,true].map(custom => {
    const group = document.createElement("optgroup");
    group.label = custom ? "我的自定义供应商" : "内置供应商";
    group.append(...data.filter(x=>Boolean(x.custom)===custom).map(x=>new Option(x.name,x.id)));
    return group;
  });
  providerSelect.replaceChildren(...groups.filter(g=>g.children.length));
  if (data.some(x => x.id === before)) providerSelect.value = before;
  renderAgentProvider();
  updateModelViews(providerSelect.value);
  renderProviderCatalog();
}
async function agentUpdate(values) {
  const result = await api("/client-connections",json(values));
  showOfficialConnections(result);
}
providerSelect.addEventListener("change", () => {
  resetOpenRouterCode();
  by("agent-provider-key").value = "";
  by("agent-backup-key").value = "";
  by("agent-backup-auth").checked = false;
  by("provider-model-filter").value = "";
  renderAgentProvider();
  updateModelViews(providerSelect.value);
  ensureProviderModels();
});
by("agent-client").addEventListener("change",agentSnippet);
function ensureProviderModels() {
  if (pickedProvider()?.connected && !providerModels.has(providerSelect.value)) void fetchProviderModels();
}
providerForm.addEventListener("submit", e => {
  e.preventDefault();
  void run(e.submitter || providerForm.querySelector("button"), async () => {
    const id = providerSelect.value;
    const provider = pickedProvider();
    if (!provider) return;
    const target = provider.custom ? {base:provider.base,protocol:provider.protocol} : {};
    await agentUpdate({id,...target,key:by("agent-provider-key").value,backupKey:by("agent-backup-key").value.trim(),authorizeBackup:by("agent-backup-auth").checked});
    if (providerSelect.value === id) {
      by("agent-provider-key").value = "";
      by("agent-backup-key").value = "";
      by("agent-backup-auth").checked = false;
    }
    providerModels.delete(id);
    if (by("chat-provider").value === id) resetChatHistory();
    status("已保存密钥，正在读取模型…");
    await fetchProviderModels(id);
  });
});
by("agent-disconnect").addEventListener("click", async e => {
  try {
    const id = providerSelect.value;
    await agentUpdate({id,disconnect:true});
    providerModels.delete(id);
    updateModelViews(id);
    status("已断开该服务商。其他服务商不受影响。");
  } catch (err) { status(err.message,true); }
});
async function fetchProviderModels(id = providerSelect.value, report = false) {
  if (!officialConnections.some(p=>p.id===id && p.connected)) return;
  const previous = providerModels.get(id);
  if (previous?.loading) return;
  const state = {items:previous?.items || [], partial:previous?.partial || false, loading:true, label:"正在读取上游模型…"};
  providerModels.set(id,state);
  updateModelViews(id);
  try {
    const d = await api("/client-models?id="+encodeURIComponent(id), {signal:AbortSignal.timeout(20000)});
    if (providerModels.get(id) !== state) return;
    const items = new Map();
    if (Array.isArray(d.data)) for (const x of d.data) {
      if (typeof x?.id !== "string" || !modelPattern.test(x.id) || items.has(x.id)) continue;
      const name = typeof (x.display_name || x.name) === "string" ? (x.display_name || x.name).slice(0,120) : "";
      items.set(x.id,{id:x.id,name});
    }
    state.items = [...items.values()];
    state.partial = d.has_more === true;
    const picked = providerPicks.get(id);
    if (!state.partial && !items.has(picked)) providerPicks.delete(id);
    if (!providerPicks.has(id) && state.items.length === 1) providerPicks.set(id,state.items[0].id);
    // A provider may offer only a page of models, or require a non-standard model list.
    state.label = state.items.length ? "上游返回 " + items.size + " 个模型，可搜索或选择。" +
      (d.has_more === true ? " 上游返回的是部分列表，其他模型可手填。" : "") :
      "上游没有返回可选模型。请按供应商文档手填模型 ID。";
  } catch (err) {
    if (providerModels.get(id) !== state) return;
    state.label = (err.name === "TimeoutError" ? "读取模型超时" : err.message) +
      (state.items.length ? "；下方显示上次读取的模型。" : "；可刷新重试或手填模型 ID。");
  }
  state.loading = false;
  updateModelViews(id);
  if ((report || providerSelect.value === id) &&
      (providerSelect.value === id || by("chat-provider").value === id)) status(state.label);
}
by("provider-test").addEventListener("click",() => void run(by("provider-test"),()=>fetchProviderModels()));
let openRouterFlow = "";
let openRouterEpoch = 0;
function resetOpenRouterCode() {
  openRouterEpoch++;
  openRouterFlow = "";
  by("openrouter-link").hidden = true;
  by("openrouter-link").removeAttribute("href");
  by("openrouter-code-section").hidden = true;
  by("openrouter-code").value = "";
}
by("openrouter-start").addEventListener("click",()=>void run(by("openrouter-start"),async()=>{
  resetOpenRouterCode();
  const epoch = openRouterEpoch;
  const d = await api("/openrouter-authorization",json({action:"start"}));
  if (epoch !== openRouterEpoch || providerSelect.value !== "openrouter") return;
  const link = new URL(d.url);
  if (link.origin !== "https://openrouter.ai" || link.pathname !== "/auth" || !d.id) throw new Error("授权链接无效。");
  openRouterFlow = d.id;
  by("openrouter-link").href = link.href;
  by("openrouter-link").hidden = false;
  by("openrouter-code-section").hidden = false;
  status("打开 OpenRouter 授权页，再把页面显示的一次性授权码填回这里。");
}));
by("openrouter-complete").addEventListener("click",()=>void run(by("openrouter-complete"),async()=>{
  const code = by("openrouter-code").value.trim();
  if (!openRouterFlow || !code || providerSelect.value !== "openrouter") throw new Error(codes.invalid_provider_authorization);
  const id = openRouterFlow;
  resetOpenRouterCode();
  await api("/openrouter-authorization",json({action:"exchange",id,code}));
  providerModels.delete("openrouter");
  await refreshOfficialConnections(false);
  if (by("chat-provider").value === "openrouter") resetChatHistory();
  status("OpenRouter 已授权，正在读取模型…");
  await fetchProviderModels("openrouter");
}));
by("openrouter-code").addEventListener("keydown",e=>{
  if(e.key === "Enter"){e.preventDefault();by("openrouter-complete").click();}
});
by("agent-reveal").addEventListener("click", () => void run(by("agent-reveal"), async () => {
  if (!by("agent-client-secret-label").hidden) { hideAgentKey(); return; }
  const epoch = revealEpoch;
  const data = await api("/client-key",json({}));
  if (epoch !== revealEpoch) return;
  agentSecret.value = data.key;
  by("agent-client-secret-label").hidden = false;
  by("agent-reveal").setAttribute("aria-expanded","true");
  by("agent-reveal").textContent = "隐藏客户端密钥";
  agentSecret.select();
}));
const customForm = by("custom-provider-form");
function showCustomProtocol() {
  const openai = by("custom-protocol").value === "openai";
  by("custom-responses-label").hidden = !openai;
  if (!openai) by("custom-responses").checked = false;
}
function openCustomForm(provider, preset = null) {
  customForm.reset();
  if (by("provider-dialog").open) closeProviderDialog();
  by("custom-provider-heading").textContent = provider ? "编辑自定义供应商" : "自定义供应商";
  by("custom-id").readOnly = Boolean(provider);
  by("custom-preset-note").textContent = preset?.note || "";
  by("custom-preset-note").hidden = !preset;
  by("custom-base").placeholder = preset?.hint || "https://api.example.com/v1";
  if (preset) {
    by("custom-id").value = preset.id;
    by("custom-name").value = preset.name;
  }
  if (provider) {
    by("custom-id").value = provider.id.slice("custom-".length);
    by("custom-name").value = provider.nameRaw;
    by("custom-base").value = provider.base;
    by("custom-protocol").value = provider.protocol;
    by("custom-responses").checked = provider.responses;
  }
  showCustomProtocol();
  showCatalogDialog("custom-dialog");
  by(preset ? "custom-base" : "custom-name").focus();
}
by("custom-add").addEventListener("click", () => openCustomForm(null));
by("custom-edit").addEventListener("click", () => {const p = pickedProvider(); if (p?.custom) openCustomForm(p);});
by("custom-cancel").addEventListener("click", () => by("custom-dialog").close());
by("custom-protocol").addEventListener("change", showCustomProtocol);
customForm.addEventListener("submit", e => {
  e.preventDefault();
  void run(e.submitter || customForm.querySelector("button"), async () => {
    const id = by("custom-id").value.trim();
    const action = by("custom-id").readOnly ? "edit" : "add";
    const d = await api("/custom-client-providers",json({action,id,name:by("custom-name").value,base:by("custom-base").value,protocol:by("custom-protocol").value,responses:by("custom-responses").checked}));
    showOfficialConnections(d);
    providerSelect.value = "custom-" + id;
    providerSelect.dispatchEvent(new Event("change"));
    by("custom-dialog").close();
    if (location.hash === "#providers") openProviderDialog(providerSelect.value);
    else by("agent-provider-key").focus();
    status(pickedProvider()?.connected ? "已更新供应商。" : "已保存供应商。输入 API Key 后点击「保存并读取模型」。");
  });
});
by("custom-delete").addEventListener("click", () => {
  const p = pickedProvider();
  if (!p?.custom || !window.confirm("删除「" + p.nameRaw + "」及本次运行的密钥？")) return;
  void run(by("custom-delete"), async () => {
    const d = await api("/custom-client-providers",json({action:"delete",id:p.id.slice("custom-".length)}));
    showOfficialConnections(d);
    providerSelect.dispatchEvent(new Event("change"));
    if (by("provider-dialog").open) closeProviderDialog();
    status("已删除该自定义供应商。");
  });
});
const relayIDs = new Set("openrouter vercel gmicloud nebius synthetic aiand opencode-go opencode-zen kilo commandcode together fireworks fireworks-nexus siliconflow siliconflow-global aihubmix nvidia modelscope pipellm 302ai cherryin".split(" "));
let catalogReferences = [];
let selectedReference = null;
const catalogGroups = [
  ["identity", "账号授权与插件", "当前只有 OpenRouter 提供内置官方授权，订阅登录未接入"],
  ["custom", "自定义", "你添加的 API 服务"],
  ["official", "供应商", "模型厂商的 API"],
  ["relay", "中转", "一个 API，可访问多个模型"],
  ["local", "本机", "在这台电脑运行的服务"],
  ["remote", "远程网关", "连接受信任的 HTTPS 服务"],
  ["templates", "网关模板", "用于配置工作台的主服务或视频服务"]
];
const catalogMarks = {
  openai:"◎", anthropic:"✳", gemini:"✦", grok:"𝕏", deepseek:"D", meta:"∞",
  kimi:"K", moonshot:"K", minimax:"≋", doubao:"▲", glm:"◈", openrouter:"↪",
  vercel:"▲", ollama:"♧", lmstudio:"≡", muse:"M"
};
function renderProviderCatalog() {
  const root = by("provider-catalog");
  const query = by("catalog-search").value.trim().toLowerCase();
  const filter = by("catalog-filter").value;
  const list = officialConnections.map(p => ({
    ...p, group:p.custom ? "custom" : p.optionalKey ? "local" : relayIDs.has(p.id) ? "relay" : "official",
    open:() => openProviderDialog(p.id),
    mode:"key", state:p.connected ? "已配置" : p.id === "openrouter" ? "Key / 授权" : p.optionalKey ? "本机" : "API Key"
  }));
  for (const ref of catalogReferences) {
    if (ref.mode === "endpoint" && officialConnections.some(p => p.id === "custom-"+ref.id)) continue;
    list.push({...ref, base:ref.hint || "", state:ref.mode === "endpoint" ? "需地址" : "未接入", open:() => openReference(ref)});
  }
  list.push({id:"muse",mode:"key",state:"本机",name:"Muse AI · muse2api",base:"http://127.0.0.1:18610/v1",group:"local",open:() => {
    window.addEventListener("hashchange", () => by("muse-connect").elements.musekey.focus(), {once:true});
    location.hash = "connections";
  }});
  for (const p of templateProviders) list.push({...p,mode:"key",group:"templates",open:() => useServiceTemplate(p),state:p.service==="video"?"视频":"主服务"});
  const visible = list.filter(p => (!filter || p.mode === filter) && [p.name,p.id,p.base].some(v => v?.toLowerCase().includes(query)));
  const groups = [];
  for (const [id,label,note] of catalogGroups) {
    const entries = visible.filter(p => p.group === id);
    if (!entries.length) continue;
    const section = document.createElement("section");
    section.className = "catalog-section";
    section.setAttribute("aria-labelledby", "catalog-group-"+id);
    const header = document.createElement("header");
    const title = document.createElement("h2");
    title.id = "catalog-group-"+id;
    title.textContent = label;
    const tip = document.createElement("span");
    tip.textContent = note;
    header.append(title,tip);
    const grid = document.createElement("div");
    grid.className = "provider-grid";
    for (const p of entries) {
      const card = document.createElement("button");
      card.className = "provider-tile";
      card.type = "button";
      card.title = p.name + (p.base ? " · "+p.base : "");
      const icon = document.createElement("span");
      icon.className = "provider-mark";
      icon.dataset.tone = String([...p.id].reduce((n,c) => n + c.charCodeAt(0),0) % 6);
      icon.setAttribute("aria-hidden","true");
      icon.textContent = catalogMarks[p.id] ?? p.name.trim().charAt(0).toUpperCase();
      const name = document.createElement("span");
      name.className = "provider-name";
      name.textContent = p.name;
      card.append(icon,name);
      if (p.state) {
        const badge = document.createElement("span");
        badge.className = "provider-tag"+(p.connected?" configured":"");
        badge.textContent = p.state;
        card.append(badge);
      }
      card.addEventListener("click",p.open);
      grid.append(card);
    }
    section.append(header,grid);
    groups.push(section);
  }
  root.replaceChildren(...groups);
  const message = by("catalog-state");
  message.textContent = !visible.length ? "没找到供应商。试试其他关键词，或点击「自定义供应商」。" : query || filter ? "找到 "+visible.length+" 项" : "";
  message.hidden = !message.textContent;
}
function openReference(ref) {
  selectedReference = ref;
  by("reference-title").textContent = ref.name;
  by("reference-note").textContent = ref.note;
  const docs = by("reference-docs");
  docs.hidden = !ref.docs?.startsWith("https://");
  if (docs.hidden) docs.removeAttribute("href"); else docs.href = ref.docs;
  by("reference-add").hidden = ref.mode !== "endpoint";
  by("reference-dialog").showModal();
}
by("reference-add").addEventListener("click",()=>{
  const ref = selectedReference;
  if (ref?.mode !== "endpoint") return;
  by("reference-dialog").close();
  const existing = officialConnections.find(p => p.id === "custom-"+ref.id);
  if (existing) openProviderDialog(existing.id);
  else openCustomForm(null,ref);
});
async function refreshProviderReferences() {
  try {
    catalogReferences = await api("/provider-reference");
    renderProviderCatalog();
  } catch {
    by("catalog-state").hidden = false;
    by("catalog-state").textContent = "部分目录未能读取。可点右上角刷新。";
  }
}
function showCatalogDialog(id) {
  const dlg = by(id);
  dlg.querySelector(".dialog-status").textContent = "";
  dlg.showModal();
}
function openProviderDialog(id) {
  providerSelect.value = id;
  providerSelect.dispatchEvent(new Event("change"));
  by("provider-dialog-title").textContent = pickedProvider()?.name || "配置供应商";
  by("provider-dialog-body").append(providerForm);
  showCatalogDialog("provider-dialog");
  by("agent-provider-key").focus();
}
function restoreProviderForm() {
  if (by("provider-dialog").open || providerForm.parentElement === by("provider-form-home")) return;
  by("provider-form-home").append(providerForm);
  for (const id of ["agent-provider-key","agent-backup-key"]) by(id).value = "";
  by("agent-backup-auth").checked = false;
  resetOpenRouterCode();
}
function closeProviderDialog() {
  by("provider-dialog").close();
  restoreProviderForm();
}
by("provider-dialog").addEventListener("close",restoreProviderForm);
by("provider-client-link").addEventListener("click",closeProviderDialog);
for (const close of document.querySelectorAll(".dialog-close")) close.addEventListener("click", () => close.closest("dialog").close());
for (const button of document.querySelectorAll(".import-open")) button.addEventListener("click",() => showCatalogDialog("import-dialog"));
by("import-dialog").addEventListener("close",() => by("provider-import").reset());
by("catalog-search").addEventListener("input",renderProviderCatalog);
by("catalog-filter").addEventListener("change",renderProviderCatalog);
by("catalog-refresh").addEventListener("click",() => void run(by("catalog-refresh"),async () => {
  await Promise.all([refreshOfficialConnections(),loadProviders(),refreshProviderReferences()]);
}));
function refreshOfficialConnections(autoDiscover = true) {
  return api("/client-connections").then(data=>{
    showOfficialConnections(data);
    if (autoDiscover && (location.hash === "#agents" || by("provider-dialog").open)) ensureProviderModels();
  }).catch(() => {
    by("agent-provider-status").textContent = "服务商目录读取失败，请刷新。";
    by("catalog-state").hidden = false;
    by("catalog-state").textContent = "无法读取供应商，点击右上角刷新重试。";
  });
}
let lanCurrent = null;
let lanBusy = false;
function forgetLanKey() {
  by("lan-key").value = "";
  by("lan-copy-key").disabled = true;
}
function lanChoices(select, choices) {
  const before = select.value;
  select.replaceChildren(...choices.map(x=>new Option(x[1],x[0])));
  if (choices.some(x=>x[0]===before)) select.value=before;
}
function renderLan(data) {
  const prior = lanCurrent;
  lanCurrent = data.share;
  if (!lanCurrent || !prior || prior.fingerprint!==lanCurrent.fingerprint) forgetLanKey();
  if (data.key && location.hash === "#lan") {
    by("lan-key").value=data.key;
    by("lan-copy-key").disabled=false;
  }
  by("lan-form").hidden=Boolean(lanCurrent);
  by("lan-active").hidden=!lanCurrent;
  lanChoices(by("lan-ip"),data.addresses.map(x=>[x.ip,x.ip+" · "+x.interface]));
  lanChoices(by("lan-target"),data.targets.map(x=>[x.id,x.name]));
  by("lan-start").disabled=!(data.addresses.length && data.targets.length);
  by("lan-status").textContent=lanCurrent?"分享进行中": !data.addresses.length?"未找到可用的私有 IPv4 地址":!data.targets.length?"请先配置要分享的上游服务":"未开启";
  if (!lanCurrent) return;
  by("lan-url").value=lanCurrent.base_url;
  by("lan-fingerprint").value=lanCurrent.fingerprint;
  by("lan-summary").textContent=lanCurrent.target+" · 剩余 "+lanCurrent.remaining+" 次 · "+new Date(lanCurrent.expires).toLocaleTimeString()+" 到期";
}
async function refreshLan() {
  if (lanBusy) return;
  lanBusy=true;
  try {renderLan(await api("/lan"));}
  catch (e){by("lan-status").textContent=e.message;}
  finally {lanBusy=false;}
}
by("lan-form").addEventListener("submit",e=>{
  e.preventDefault();
  if(lanBusy)return;
  lanBusy=true;
  void run(by("lan-start"), async()=>{
    try {
      renderLan(await api("/lan",json({action:"start",ip:by("lan-ip").value,target:by("lan-target").value,port:Number(by("lan-port").value),minutes:Number(by("lan-minutes").value),calls:Number(by("lan-calls").value)})));
      status("分享已开启。请只把地址、证书和分享密钥发给你授权的人。");
    } finally {lanBusy=false;}
  });
});
by("lan-stop").addEventListener("click",()=>void run(by("lan-stop"),async()=>{
  if(lanBusy)return;
  lanBusy=true;
  try {renderLan(await api("/lan",json({action:"stop"})));status("分享已停止，旧密钥已失效。");}
  finally {lanBusy=false;}
}));
by("lan-refresh").addEventListener("click",()=>void refreshLan());
by("lan-copy-url").addEventListener("click",()=>void run(by("lan-copy-url"),async()=>{await navigator.clipboard.writeText(by("lan-url").value);status("已复制分享地址。");}));
by("lan-copy-key").addEventListener("click",()=>void run(by("lan-copy-key"),async()=>{await navigator.clipboard.writeText(by("lan-key").value);status("已复制分享密钥。");}));
by("lan-download-cert").addEventListener("click",()=>{
  if(!lanCurrent)return;
  const url=URL.createObjectURL(new Blob([lanCurrent.certificate],{type:"application/x-pem-file"}));
  const a=document.createElement("a");a.href=url;a.download="genfuse-lan.pem";a.click();
  setTimeout(()=>URL.revokeObjectURL(url),1000);
});
setInterval(()=>{if(!document.hidden && location.hash==="#lan")void refreshLan();},5000);
let usagePending = false;
const usageNumber = new Intl.NumberFormat("zh-CN");
async function loadUsage() {
  if (usagePending) return;
  usagePending = true;
  try {
    const data = await api("/usage");
    const t = data.totals;
    const fmt = n => usageNumber.format(n);
    by("usage-calls").textContent = fmt(t.calls);
    by("usage-failed").textContent = fmt(t.failed) + " 次失败";
    by("usage-total").textContent = t.reported ? fmt(t.total) : "—";
    by("usage-split").textContent = t.reported ? "输入 "+(t.input_reported?fmt(t.input):"—")+" / 输出 "+(t.output_reported?fmt(t.output):"—") : "尚无上游用量回报";
    by("usage-missing").textContent = fmt(t.missing);
    by("usage-storage").textContent = data.save_error ? "用量无法保存，本次仍可查看" : data.persistent ? "累计用量 · 本机保存" : "本次运行";
    const table = by("usage-rows");
    table.replaceChildren();
    for (const x of data.providers) {
      const row = table.insertRow();
      for (const y of [x.name,fmt(x.calls),fmt(x.failed),x.input_reported?fmt(x.input):"—",x.output_reported?fmt(x.output):"—",x.reported?fmt(x.total):"—",fmt(x.reported),fmt(x.missing)]) row.insertCell().textContent = y;
    }
    if (!table.rows.length) {
      const cell=table.insertRow().insertCell();
      cell.colSpan=8;cell.className="empty";cell.textContent="还没有转发调用";
    }
  } catch (e) { by("usage-storage").textContent = e.message; }
  finally { usagePending = false; }
}
by("usage-refresh").addEventListener("click", () => void run(by("usage-refresh"),loadUsage));
setInterval(() => {if (!document.hidden && location.hash==="#usage") void loadUsage();},5000);
let modelCatalog = null;
const kindLabels = {chat:"对话", image:"图片", video:"视频"};
const aliasForm = by("alias-form");
async function loadAliases() {
  aliasRows = await api("/model-aliases");
  const table = by("alias-rows");
  table.replaceChildren();
  if (!aliasRows.length) {
    const td = table.insertRow().insertCell();
    td.colSpan = 4;
    td.className = "empty";
    td.textContent = "还没有自定义模型。";
  }
  for (const entry of aliasRows) {
    const row = table.insertRow();
    for (const value of [entry.alias, entry.model, kindLabels[entry.kind]]) row.insertCell().textContent = value;
    const cell = row.insertCell();
    for (const [label, action] of [
      ["使用", () => {
        preferredModel = entry;
        location.hash = entry.kind;
      }],
      ["编辑", () => {
        for (const key of ["alias","model","kind"]) aliasForm.elements[key].value = entry[key];
        aliasForm.elements.model.focus();
      }],
      ["移除", () => void run(cell.lastElementChild, async () => {
        await api("/model-aliases", {...json(entry),method:"DELETE"});
        await loadAliases();
        status("已移除自定义模型。");
      })],
    ]) {
      const btn = document.createElement("button");
      btn.type = "button";
      btn.className = "secondary";
      btn.textContent = label;
      btn.addEventListener("click", action);
      cell.append(btn, " ");
    }
  }
  modelOptions();
}
aliasForm.addEventListener("submit", e => {
  e.preventDefault();
  void run(e.submitter || aliasForm.querySelector("button"), async () => {
    const data = Object.fromEntries(new FormData(aliasForm));
    data.alias = data.alias.trim();
    data.model = data.model.trim();
    await api("/model-aliases", json(data));
    aliasForm.reset();
    await loadAliases();
    status("已保存自定义模型。");
  });
});
loadAliases().catch(() => {
  const td = by("alias-rows").querySelector("td");
  if (td) td.textContent = "自定义模型读取失败，请刷新页面。";
});
function modelRows(ids) {
  modelCatalog = ids;
  const rows = by("model-rows");
  rows.replaceChildren();
  const filter = by("model-search").value.trim().toLowerCase();
  const found = (ids || []).filter(id => id.toLowerCase().includes(filter));
  if (!found.length) {
    const td = rows.insertRow().insertCell();
    td.colSpan = 2; td.className = "empty";
    td.textContent = ids === null ? "点击「刷新模型」读取列表。" : "没有匹配模型。";
  }
  for (const id of found) {
    const tr = rows.insertRow();
    const code = document.createElement("code");
    code.textContent = id;
    tr.insertCell().append(code);
    const btn = document.createElement("button");
    btn.type = "button"; btn.className = "secondary"; btn.textContent = "用于对话";
    btn.addEventListener("click", () => { preferredChat = id; location.hash = "chat"; });
    tr.insertCell().append(btn);
  }
}
async function fetchModels(autoFill) {
  const d = await api("/v1/models");
  by("model-ids").replaceChildren();
  const ids = [...new Set((Array.isArray(d.data) ? d.data : []).map(x => x?.id).filter(x => typeof x === "string" && x.length <= 256))].slice(0,300);
  modelRows(ids);
  modelOptions();
  if (autoFill && !by("model").value && ids.length) by("model").value = ids[0];
  status(ids.length ? "已读取 " + ids.length + " 个模型。" : "没有读到模型列表，请手动填写模型 ID。");
}
by("model-search").addEventListener("input", () => modelRows(modelCatalog));
by("list").addEventListener("click", () => void run(by("list"), () => {
  const id = by("mode").value === "chat" ? by("chat-provider").value : "";
  return id ? fetchProviderModels(id,true) : fetchModels(true);
}));
by("refresh-models").addEventListener("click", () => void run(by("refresh-models"), () => fetchModels(false)));
const localFileDataURL = file => new Promise((resolve, reject) => {
  const reader = new FileReader();
  reader.onload = () => resolve(reader.result);
  reader.onerror = reader.onabort = () => reject(new Error("无法读取参考图。"));
  reader.readAsDataURL(file);
});
const validId = id => /^[A-Za-z0-9_-]{1,128}$/.test(id);
by("generate").addEventListener("submit", e => {
  e.preventDefault();
  void run(by("submit"), async () => {
    const mode = by("mode").value;
    const target = resultId(mode);
    const model = by("model").value.trim();
    const prompt = by("prompt").value.trim();
    if (!model || !prompt) throw new Error("请填写模型和提示词。");
    status(mode === "chat" ? "等待回复…" : "正在提交…");
    if (mode === "chat") {
      const provider = by("chat-provider").value;
      const route = provider ? "/client-chat?id=" + encodeURIComponent(provider) : "/v1/chat/completions";
      const nextTarget = JSON.stringify([provider,model]);
      if (chatTarget !== nextTarget) resetChatHistory();
      chatTarget = nextTarget;
      const epoch = chatEpoch;
      const messages = [...history, {role:"user", content:prompt}];
      const d = await api(route, json({model,messages,stream:false}));
      if (epoch !== chatEpoch) return;
      const msg = d.choices?.[0]?.message?.content;
      if (typeof msg !== "string") throw new Error("对话接口未返回文本内容。");
      history = [...messages, {role:"assistant", content:msg}].slice(-40);
      resetOutput(target);
      for (const x of history) output(x.role === "user" ? "你" : "助手", x.content, target);
      if (by("prompt").value.trim() === prompt) by("prompt").value = "";
      status("已收到回复。");
    } else if (mode === "image") {
      const d = await api("/v1/images/generations", json(musePrimary ? {model,prompt,response_format:"b64_json"} : {model,prompt}));
      resetOutput(target); showImages(d, target); status("已收到图片结果。");
    } else {
      let init;
      if (mode === "i2v") {
        const f = by("ref-file").files[0];
        if (!f || !["image/png","image/jpeg","image/webp"].includes(f.type) || f.size > 20*1024*1024) throw new Error("请选择不超过 20 MB 的 PNG、JPEG 或 WebP。");
        if (museVideo) {
          init = json({model,prompt,reference_image:await localFileDataURL(f)});
        } else {
          const body = new FormData();
          body.set("model",model); body.set("prompt",prompt); body.set("input_reference",f);
          init = {method:"POST", body};
        }
      } else {
        init = json({model,prompt});
      }
      const d = await api("/v1/videos", init);
      if (typeof d.id === "string" && validId(d.id)) { by("job-id").value = d.id; }
      resetOutput(target); output("视频任务", JSON.stringify(d, null, 2), target);
      status("任务已提交。可在下方查看状态，完成后下载。");
    }
  });
});
by("job").addEventListener("submit", e => {
  e.preventDefault();
  void run(e.submitter || by("job").querySelector("button"), async () => {
    const id = by("job-id").value.trim();
    if (!validId(id)) throw new Error("请填写有效任务 ID。");
    const data = await api("/v1/videos/" + id);
    resetOutput("job-output"); output("视频状态", JSON.stringify(data, null, 2), "job-output"); status("状态已更新。");
  });
});
by("download").addEventListener("click", () => void run(by("download"), async () => {
  const id = by("job-id").value.trim();
  if (!validId(id)) throw new Error("请填写有效任务 ID。");
  status("正在读取视频…");
  const blob = await api("/v1/videos/" + id + "/content", {}, "video");
  const url = URL.createObjectURL(blob);
  resetOutput("job-output"); outputURLs.push(url);
  const a = document.createElement("a");
  a.href = url; a.download = id + (blob.type === "video/webm" ? ".webm" : ".mp4");
  a.textContent = "保存视频文件"; by("job-output").append(a); a.click();
  status("视频已准备好。");
}));
page();
api("/settings").then(cfg => { showConnections(cfg); by("local").textContent = "网关运行中"; by("gateway-card").textContent = "运行中"; })
.catch(e => { by("local").textContent = "无法连接"; by("gateway-card").textContent = "连接失败"; by("local").parentElement.classList.add("offline"); status(e.message, true); });
