const assert = require("node:assert/strict");
const child = require("node:child_process");
const http = require("node:http");
const fs = require("node:fs");
const os = require("node:os");
const path = require("node:path");
const {chromium} = require(process.env.PLAYWRIGHT_MODULE || "playwright");
const wait = ms => new Promise(r => setTimeout(r,ms));

(async () => {
  const calls = [];
  const mock = http.createServer(async (req,res)=>{
    const [vendor, , endpoint] = req.url.slice(1).split("/");
    const key = req.headers.authorization;
    res.setHeader("content-type","application/json");
    calls.push({vendor,endpoint,key});
    if (key !== "Bearer mock-"+vendor || req.headers["x-genfuse-panel"]) {
      res.writeHead(401).end(JSON.stringify({error:{message:"key rejected by mock"}}));
      return;
    }
    if (endpoint === "models") {
      res.end(JSON.stringify({data:vendor==="empty" ? [] : [
        {id:vendor+"/fast",display_name:"Fast "+vendor},
        {id:vendor+"/quality",name:"Quality "+vendor},
        {id:vendor+"/fast"}
      ]}));
    } else {
      let raw = "";
      for await(const chunk of req) raw += chunk;
      calls.at(-1).payload = JSON.parse(raw);
      res.end(JSON.stringify({choices:[{message:{content:vendor+":"+calls.at(-1).payload.model}}]}));
    }
  });
  const tmp = fs.mkdtempSync(path.join(os.tmpdir(),"genfuse-picker-"));
  let gateway, browser;
  try {
    await new Promise(r=>mock.listen(0,"127.0.0.1",r));
    const probe = http.createServer();
    await new Promise(r=>probe.listen(0,"127.0.0.1",r));
    const port = probe.address().port;
    await new Promise(r=>probe.close(r));
    const origin = "http://127.0.0.1:"+port;
    gateway = child.spawn(process.env.GENFUSE_BIN,["--web"],{stdio:"ignore",env:{...process.env,
      XDG_CONFIG_HOME:tmp,XDG_CACHE_HOME:tmp,GATEWAY_LISTEN:"127.0.0.1:"+port,PRIMARY_BASE_URL:"",PRIMARY_API_KEY:"",VIDEO_BASE_URL:"",VIDEO_API_KEY:""
    }});
    for(let i=0;i<40;i++) {
      if (await fetch(origin+"/healthz").then(r=>r.ok).catch(()=>false)) break;
      await wait(100);
    }
    browser = await chromium.launch({executablePath:process.env.CHROME_BIN,args:["--no-sandbox","--no-zygote","--single-process","--disable-gpu"],env:{...process.env,XDG_CACHE_HOME:tmp}});
    const p = await browser.newPage({viewport:{width:420,height:800}});
    p.setDefaultTimeout(6000);
    const errors = [];
    p.on("pageerror",e=>errors.push(e.message));
    await p.goto(origin+"/#providers");
    const l = s=>p.locator("#"+s);
    async function configure(vendor,key="mock-"+vendor) {
      await l("custom-add").click();
      await l("custom-name").fill("Mock "+vendor);
      await l("custom-id").fill(vendor);
      await l("custom-base").fill("http://127.0.0.1:"+mock.address().port+"/"+vendor+"/v1");
      await l("custom-provider-form").locator('button[type="submit"]').click();
      await l("agent-provider-key").fill(key);
      await l("agent-provider-form").locator('button[type="submit"]').click();
      await p.waitForFunction(()=>document.getElementById("provider-model-state").textContent.includes("上游返回") || document.getElementById("provider-model-state").textContent.includes("手填"));
    }
    await configure("alpha");
    await p.waitForFunction(()=>document.getElementById("provider-model-choices").options.length===3);
    assert.equal(await l("provider-model-fallback").isVisible(),false);
    await l("provider-model-filter").fill("Quality");
    await l("provider-model-choices").selectOption("alpha/quality");
    assert.equal(await l("provider-model-id").inputValue(),"alpha/quality");
    await l("provider-use-client").click();
    await p.waitForURL("**/#agents");
    assert.match(await l("agent-snippet").inputValue(),/alpha\/quality/);
    await p.goto(origin+"/#providers");
    const alpha = p.getByRole("button",{name:/Mock alpha/});
    await alpha.click();
    await l("provider-model-choices").selectOption("alpha/quality");
    await l("provider-use-chat").click();
    await p.waitForURL("**/#chat");
    assert.equal(await l("chat-provider").inputValue(),"custom-alpha");
    assert.equal(await l("model").inputValue(),"alpha/quality");
    await l("prompt").fill("one");
    await l("submit").click();
    await p.getByText("alpha:alpha/quality",{exact:true}).waitFor();
    await l("chat-model-choice").selectOption("alpha/fast");
    await l("prompt").fill("two");
    await l("submit").click();
    await p.getByText("alpha:alpha/fast",{exact:true}).waitFor();
    assert.equal(calls.at(-1).payload.messages.length,1);
    assert.equal(calls.at(-1).payload.messages[0].content,"two");
    await p.goto(origin+"/#providers");
    await configure("beta");
    await l("provider-model-choices").selectOption("beta/fast");
    await l("provider-use-chat").click();
    await p.waitForURL("**/#chat");
    assert.equal(await l("chat-provider").inputValue(),"custom-beta");
    await l("prompt").fill("three");
    await l("submit").click();
    await p.getByText("beta:beta/fast",{exact:true}).waitFor();
    assert.equal(calls.at(-1).payload.messages.length,1);
    await p.goto(origin+"/#providers");
    await configure("empty");
    await l("provider-model-fallback").locator("summary").click();
    await l("provider-model-id").fill("empty/manual");
    assert.equal(await l("provider-use-chat").isEnabled(),true);
    await p.keyboard.press("Escape");
    // Keep the authorization's start handler real; simulate exchange and provider model replies.
    let exchanged = false, listed = 0;
    await p.route("**/panel/openrouter-authorization",async r=>{
      const data=r.request().postDataJSON();
      if(data.action==="start") return r.continue();
      assert.equal(data.action,"exchange");
      assert.equal(data.code,"test-one-time-code");
      assert.ok(data.id);
      exchanged=true;
      return r.fulfill({json:{connected:true}});
    });
    await p.route("**/panel/client-connections",async r=>{
      if(r.request().method()!=="GET" || !exchanged) return r.continue();
      const response=await r.fetch();
      const list=await response.json();
      for(const provider of list) if(provider.id==="openrouter") provider.connected=true;
      await r.fulfill({response,json:list});
    });
    await p.route("**/panel/client-models?id=openrouter",r=>{
      assert.ok(exchanged);
      listed++;
      return r.fulfill({json:{data:[{id:"mock/a",name:"OAuth A"},{id:"mock/b",name:"OAuth B"}]}});
    });
    await p.goto(origin+"/#providers");
    await p.getByRole("button",{name:/^OpenRouter/}).click();
    await l("openrouter-start").click();
    await l("openrouter-code").fill("test-one-time-code");
    assert.match(await l("openrouter-link").getAttribute("href"),/^https:\/\/openrouter\.ai\/auth/);
    await l("openrouter-complete").click();
    await l("provider-model-choices").selectOption("mock/b");
    assert.equal(await l("provider-model-id").inputValue(),"mock/b");
    assert.equal(await l("provider-model-fallback").isVisible(),false);
    assert.equal(listed,1);
    assert.match(await p.locator("body").innerText(),/v1\.0\.0/);
    assert.deepEqual(errors,[]);
    console.log("PASS: auto-discovery, search, dedupe, client configuration, upstream routing, switch isolation, manual fallback, and OpenRouter authorization UI");
  } finally {
    await browser?.close();
    gateway?.kill();
    mock.close();
    fs.rmSync(tmp,{recursive:true,force:true});
  }
})().catch(err=>{console.error(err);process.exitCode=1;});
