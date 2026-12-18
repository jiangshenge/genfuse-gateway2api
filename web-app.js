"use strict";
const by = id => document.getElementById(id);
const token = document.querySelector('meta[name="genfuse-panel"]').content;
let history = [];
let outputURLs = [];
const status = (t, error = false) => {
  by("message").textContent = t;
  by("message").classList.toggle("error", error);
};
const codes = {
  upstream_not_configured: "还没有连接这个服务。请在上方填入 API 地址和密钥。",
  upstream_unavailable: "无法连接上游服务。请检查地址和网络。",
  invalid_panel_session: "网页会话已失效，请刷新。",
  "missing or invalid upstream key": "请填写有效的 API Key。",
  "invalid upstream base URL": "API 地址格式不正确。",
  "upstream requires HTTPS or loopback HTTP": "API 地址需要用 HTTPS；只允许本机回环地址使用 HTTP。",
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
const showConnections = cfg => {
  by("connections").textContent = "主服务：" + (cfg.primary ? "已配置" : "未配置") + " · 视频：" + (cfg.video ? "已配置" : "未配置");
  if (!cfg.primary && !cfg.video) by("settings").open = true;
};
const run = async (button, task) => {
  button.disabled = true;
  try { await task(); } catch (e) { status(e.message || "请求失败。", true); }
  finally { button.disabled = false; }
};
function resetOutput() {
  for (const url of outputURLs) URL.revokeObjectURL(url);
  outputURLs = [];
  by("output").replaceChildren();
}
function output(label, value) {
  const title = document.createElement("strong");
  const p = document.createElement("pre");
  title.textContent = label;
  p.textContent = value;
  by("output").append(title, p);
}
function showImages(data) {
  let shown = 0;
  for (const item of Array.isArray(data?.data) ? data.data.slice(0, 8) : []) {
    let src;
    if (typeof item?.b64_json === "string" && /^[A-Za-z0-9+/]+={0,2}$/.test(item.b64_json)) src = "data:image/png;base64," + item.b64_json;
    else {
      try { const u = new URL(item?.url); if (u.protocol === "https:" && !u.username && !u.password) src = u.href; } catch {}
    }
    if (!src) continue;
    const img = document.createElement("img");
    img.alt = "生成的图片";
    img.src = src;
    by("output").append(img);
    shown++;
  }
  if (!shown) output("图片服务返回", JSON.stringify(data, null, 2));
}
function modelOptions() {
  by("list").hidden = !["chat","image"].includes(by("mode").value);
  by("clear").hidden = by("mode").value !== "chat";
  by("ref-label").hidden = by("mode").value !== "i2v";
  by("ref-file").required = by("mode").value === "i2v";
  by("model").placeholder = by("mode").value === "chat" ? "例如 deepseek-chat" : "填写上游支持的模型 ID";
}
by("mode").addEventListener("change", () => { by("model").value = ""; by("model-ids").replaceChildren(); modelOptions(); });
by("clear").addEventListener("click", () => { history = []; resetOutput(); status("对话已清空。"); });
for (const form of document.querySelectorAll("form.config")) {
  const preset = form.querySelector(".preset");
  if (preset) preset.addEventListener("click", () => {
    form.elements.base.value = "https://api.deepseek.com";
    if (by("mode").value === "chat") by("model").value = "deepseek-chat";
    form.elements.key.focus();
  });
  form.addEventListener("submit", e => {
    e.preventDefault();
    void run(e.submitter || form.querySelector("button"), async () => {
      const cfg = await api("/settings", json({service:form.dataset.service, base:form.elements.base.value, key:form.elements.key.value}));
      form.elements.key.value = "";
      showConnections(cfg);
      status("配置已应用。可以发送请求测试模型。");
    });
  });
  const disconnect = form.querySelector(".disconnect");
  disconnect.addEventListener("click", () => void run(disconnect, async () => {
    const cfg = await api("/settings", json({service:form.dataset.service, base:"", key:""}));
    form.reset();
    showConnections(cfg);
    status("已断开该服务。");
  }));
}
by("list").addEventListener("click", () => void run(by("list"), async () => {
  const d = await api("/v1/models");
  by("model-ids").replaceChildren();
  const ids = (Array.isArray(d.data) ? d.data : []).map(x => x?.id).filter(x => typeof x === "string").slice(0, 300);
  for (const id of ids) by("model-ids").append(new Option(id, id));
  if (!by("model").value && ids.length) by("model").value = ids[0];
  status(ids.length ? "已读取 " + ids.length + " 个模型，可在模型输入框选择。" : "没有读到模型列表，请手动填写模型 ID。");
}));
const validId = id => /^[A-Za-z0-9_-]{1,128}$/.test(id);
by("generate").addEventListener("submit", e => {
  e.preventDefault();
  void run(by("submit"), async () => {
    const mode = by("mode").value;
    const model = by("model").value.trim();
    const prompt = by("prompt").value.trim();
    if (!model || !prompt) throw new Error("请填写模型和提示词。");
    status(mode === "chat" ? "等待回复…" : "正在提交…");
    if (mode === "chat") {
      const messages = [...history, {role:"user", content:prompt}];
      const d = await api("/v1/chat/completions", json({model,messages,stream:false}));
      const msg = d.choices?.[0]?.message?.content;
      if (typeof msg !== "string") throw new Error("对话接口未返回文本内容。");
      history = [...messages, {role:"assistant", content:msg}].slice(-40);
      resetOutput();
      for (const x of history) output(x.role === "user" ? "你" : "助手", x.content);
      if (by("prompt").value.trim() === prompt) by("prompt").value = "";
      status("已收到回复。");
    } else if (mode === "image") {
      const d = await api("/v1/images/generations", json({model,prompt}));
      resetOutput(); showImages(d); status("已收到图片结果。");
    } else {
      let init;
      if (mode === "i2v") {
        const f = by("ref-file").files[0];
        if (!f || !["image/png","image/jpeg","image/webp"].includes(f.type) || f.size > 20*1024*1024) throw new Error("请选择不超过 20 MB 的 PNG、JPEG 或 WebP。");
        const body = new FormData();
        body.set("model",model); body.set("prompt",prompt); body.set("input_reference",f);
        init = {method:"POST", body};
      } else {
        init = json({model,prompt});
      }
      const d = await api("/v1/videos", init);
      if (typeof d.id === "string" && validId(d.id)) { by("job-id").value = d.id; document.querySelector(".jobs").open = true; }
      resetOutput(); output("视频任务", JSON.stringify(d, null, 2));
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
    resetOutput(); output("视频状态", JSON.stringify(data, null, 2)); status("状态已更新。");
  });
});
by("download").addEventListener("click", () => void run(by("download"), async () => {
  const id = by("job-id").value.trim();
  if (!validId(id)) throw new Error("请填写有效任务 ID。");
  status("正在读取视频…");
  const blob = await api("/v1/videos/" + id + "/content", {}, "video");
  const url = URL.createObjectURL(blob);
  resetOutput(); outputURLs.push(url);
  const a = document.createElement("a");
  a.href = url; a.download = id + (blob.type === "video/webm" ? ".webm" : ".mp4");
  a.textContent = "保存视频文件"; by("output").append(a); a.click();
  status("视频已准备好。");
}));
modelOptions();
api("/settings").then(cfg => { showConnections(cfg); by("local").textContent = "本地服务运行中"; })
.catch(e => { by("local").textContent = "无法连接"; status(e.message, true); });
