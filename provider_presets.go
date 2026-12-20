package main

// Provider presets were cross-checked against magpie 55e49a7 (MIT).
// These are explicit API entry points; this gateway does not import sessions or plugins.
var extraProviderPresets = []officialProvider{
	{"meta", "Meta Model API", "https://api.meta.ai/v1", "openai", "https://dev.meta.ai/docs/overview"},
	{"moonshot", "Kimi", "https://api.moonshot.ai/v1", "openai", "https://platform.kimi.ai"},
	{"kimi-code", "Kimi Code", "https://api.kimi.ai/coding/v1", "openai", "https://www.kimi.ai/code"},
	{"kimi-code-cn", "Kimi Code (China)", "https://api.kimi.com/coding/v1", "openai", "https://www.kimi.com/code"},
	{"zai", "Z.ai", "https://api.z.ai/api/paas/v4", "openai", "https://z.ai"},
	{"minimax-global", "MiniMax（国际站）", "https://api.minimax.io/v1", "openai", "https://platform.minimax.io"},
	{"stepfun", "StepFun", "https://api.stepfun.ai/v1", "openai", "https://platform.stepfun.ai"},
	{"stepfun-cn", "StepFun (China)", "https://api.stepfun.com/v1", "openai", "https://platform.stepfun.com"},
	{"xiaomi", "Xiaomi MiMo", "https://api.xiaomimimo.com/v1", "openai", "https://platform.xiaomimimo.com"},
	{"longcat", "LongCat", "https://api.longcat.chat/openai/v1", "openai", "https://longcat.chat/platform/docs/zh/api-docs"},
	{"teleai", "TeleAI", "https://api-maas.teleai.com.cn/v1", "openai", "https://www.teleai.com.cn/docOverview"},
	{"baidu-qianfan", "Baidu Qianfan", "https://qianfan.baidubce.com/v2", "openai", "https://cloud.baidu.com/doc/qianfan/s/Dmrabu8b6"},
	{"tencent-cloud", "Tencent Cloud", "https://tokenhub.tencentmaas.com/v1", "openai", "https://cloud.tencent.com/document/product/1823/130060"},
	{"huaweicloud", "Huawei Cloud MaaS", "https://api.modelarts-maas.com/openai/v1", "openai", "https://support.huaweicloud.com/Token-plan-maas/tokenplan-maas-0001.html"},
	{"volcengine", "Volcengine Ark", "https://ark.cn-beijing.volces.com/api/coding/v3", "openai", "https://www.volcengine.com/docs/82379/1925114"},
	{"qwen-token-plan", "Qwen Token Plan", "https://token-plan.maas.qianwenaiapi.com/compatible-mode/v1", "openai", "https://platform.qianwenai.com/docs/token-plan/overview"},
	{"bailian-token-plan", "Bailian Token Plan", "https://token-plan.cn-beijing.maas.aliyuncs.com/compatible-mode/v1", "openai", "https://help.aliyun.com/zh/model-studio/token-plan-overview"},
	{"alibaba-token-plan", "Alibaba Cloud Token Plan", "https://token-plan.ap-southeast-1.maas.aliyuncs.com/compatible-mode/v1", "openai", "https://www.alibabacloud.com/help/en/model-studio/token-plan-personal-quick-start"},
	{"qwencloud-token-plan", "Qwen Cloud Token Plan", "https://token-plan.maas.qwencloudapi.com/compatible-mode/v1", "openai", "https://docs.qwencloud.com/token-plan/overview"},
	{"mistral", "Mistral", "https://api.mistral.ai/v1", "openai", "https://docs.mistral.ai/api/"},
	{"voyage", "Voyage AI", "https://api.voyageai.com/v1", "openai", "https://docs.voyageai.com"},
	{"groq", "Groq", "https://api.groq.com/openai/v1", "openai", "https://console.groq.com"},
	{"bedrock", "Amazon Bedrock", "https://bedrock-runtime.us-east-1.amazonaws.com/openai/v1", "openai", "https://docs.aws.amazon.com/bedrock/latest/userguide/inference-chat-completions.html"},
	{"bedrock-mantle", "Amazon Bedrock (Mantle)", "https://bedrock-mantle.us-east-1.api.aws/v1", "openai", "https://docs.aws.amazon.com/bedrock/latest/userguide/endpoints.html"},
	{"ollama-cloud", "Ollama Cloud", "https://ollama.com/v1", "openai", "https://docs.ollama.com/cloud"},
	{"nous", "Nous Portal", "https://inference-api.nousresearch.com/v1", "openai", "https://portal.nousresearch.com"},
	{"openrouter", "OpenRouter", "https://openrouter.ai/api/v1", "openai", "https://openrouter.ai"},
	{"vercel", "Vercel AI Gateway", "https://ai-gateway.vercel.sh/v1", "openai", "https://vercel.com/docs/ai-gateway"},
	{"gmicloud", "GMI Cloud", "https://api.gmi-serving.com/v1", "openai", "https://www.gmicloud.ai"},
	{"nebius", "Nebius Token Factory", "https://api.tokenfactory.nebius.com/v1", "openai", "https://docs.tokenfactory.nebius.com"},
	{"synthetic", "Synthetic", "https://api.synthetic.new/openai/v1", "openai", "https://dev.synthetic.new/docs/api/overview"},
	{"aiand", "ai&", "https://api.aiand.com/v1", "openai", "https://docs.aiand.com"},
	{"opencode-go", "OpenCode Go", "https://opencode.ai/zen/go/v1", "openai", "https://opencode.ai/docs/go/"},
	{"opencode-zen", "OpenCode Zen", "https://opencode.ai/zen/v1", "openai", "https://opencode.ai/docs/zen"},
	{"kilo", "Kilo Gateway", "https://api.kilo.ai/api/openrouter", "openai", "https://kilo.ai/docs/gateway"},
	{"commandcode", "Command Code", "https://api.commandcode.ai/provider/v1", "openai", "https://commandcode.ai/docs/provider"},
	{"together", "Together AI", "https://api.together.xyz/v1", "openai", "https://api.together.ai"},
	{"fireworks", "Fireworks", "https://api.fireworks.ai/inference/v1", "openai", "https://fireworks.ai"},
	{"fireworks-nexus", "Fireworks Nexus", "https://api.fireworks.ai/inference/v1", "openai", "https://docs.fireworks.ai/nexus"},
	{"siliconflow", "SiliconFlow", "https://api.siliconflow.cn/v1", "openai", "https://cloud.siliconflow.cn"},
	{"nvidia", "NVIDIA NIM", "https://integrate.api.nvidia.com/v1", "openai", "https://build.nvidia.com"},
	{"modelscope", "ModelScope", "https://api-inference.modelscope.cn/v1", "openai", "https://modelscope.cn/docs/model-service/API-Inference/intro"},
	{"pipellm", "PipeLLM", "https://api.pipellm.ai/openai/v1", "openai", "https://www.pipellm.ai"},
	{"302ai", "302.AI", "https://api.302.ai/v1", "openai", "https://302.ai"},
	{"cherryin", "CherryIN", "https://open.cherryin.ai/v1", "openai", "https://open.cherryin.ai"},
	{"ollama", "Ollama", "http://127.0.0.1:11434/v1", "openai", "https://docs.ollama.com/api/openai-compatibility"},
	{"lmstudio", "LM Studio", "http://127.0.0.1:1234/v1", "openai", "https://lmstudio.ai/docs/developer/openai-compat"},
	{"omlx", "oMLX", "http://127.0.0.1:8000/v1", "openai", "https://github.com/jundot/omlx"},
	{"mlx-serve", "MLX-Serve", "http://127.0.0.1:11234/v1", "openai", ""},
	{"llama-cpp", "llama.cpp", "http://127.0.0.1:8080/v1", "openai", "https://github.com/ggml-org/llama.cpp/tree/master/tools/server"},
	{"meta-messages", "Meta Muse · Messages", "https://api.meta.ai/v1", "anthropic", "https://dev.meta.ai/docs/protocols"},
	{"siliconflow-global", "硅基流动 · 国际", "https://api.siliconflow.com/v1", "openai", "https://docs.siliconflow.com/en/"},
	{"qwen-legacy-cn", "通义千问 · 北京（兼容旧地址）", "https://dashscope.aliyuncs.com/compatible-mode/v1", "openai", "https://help.aliyun.com/zh/model-studio/compatibility-of-openai-with-dashscope"},
	{"qwen-legacy-global", "通义千问 · 新加坡（兼容旧地址）", "https://dashscope-intl.aliyuncs.com/compatible-mode/v1", "openai", "https://www.alibabacloud.com/help/en/model-studio/qwen-api-via-openai-chat-completions"},
	{"aihubmix", "AiHubMix", "https://aihubmix.com/v1", "openai", "https://aihubmix.com/apps/openai-python"},
	{"perplexity", "Perplexity Orchestrator", "https://api.perplexity.ai/orchestrator/v1", "openai", "https://docs.perplexity.ai/docs/orchestrator/quickstart"},
	{"sonar", "Perplexity Sonar", "https://api.perplexity.ai", "openai", "https://docs.perplexity.ai/docs/sonar/quickstart"},
}

// Entries without a fixed compatible endpoint describe the setup route.
// No subscription token, browser session, or plugin is consumed by this catalog.
type providerReference struct {
	ID    string `json:"id"`
	Name  string `json:"name"`
	Group string `json:"group"`
	Mode  string `json:"mode"`
	Note  string `json:"note"`
	Docs  string `json:"docs"`
	Hint  string `json:"hint,omitempty"`
}

var otherProviderReferences = []providerReference{
	{"vertex", "Google Vertex AI", "official", "unavailable", "此 Magpie 入口使用 Google Cloud 项目和身份授权；GenFuse 尚未接入该流程。普通 Gemini API Key 请使用 Google Gemini 条目。", "https://docs.cloud.google.com/gemini-enterprise-agent-platform/models", ""},
	{"qwen", "Qwen", "official", "endpoint", "填写阿里云控制台为你的地域或工作区分配的 OpenAI 兼容 Base URL。", "https://www.alibabacloud.com/help/en/model-studio/compatibility-of-openai-with-dashscope", "https://dashscope-intl.aliyuncs.com/compatible-mode/v1"},
	{"qwen-cn", "Qwen (China)", "official", "endpoint", "填入你的百炼工作区的 OpenAI 兼容 API 根地址，并使用同工作区签发的 API Key。", "https://help.aliyun.com/zh/model-studio/compatibility-of-openai-with-dashscope", "https://dashscope.aliyuncs.com/compatible-mode/v1"},
	{"qwen-cloud", "Qwen Cloud", "official", "endpoint", "填入控制台提供的工作区 API 地址；不要把不同区域的密钥混用。", "https://docs.qwencloud.com/developer-guides/getting-started/regions", ""},
	{"azure-openai", "Azure OpenAI", "official", "endpoint", "需要资源自己的 OpenAI v1 地址和 API Key；模型 ID 填 Azure 部署名称。不要粘贴网页登录凭据。", "https://learn.microsoft.com/en-us/azure/ai-foundry/openai/latest", "https://你的资源.openai.azure.com/openai/v1"},
	{"clinepass", "ClinePass", "relay", "unavailable", "Cline 已关闭新账号注册，并宣布 ClinePass 将于 2027-01-15 停用；GenFuse 不接入此登录。", "https://docs.cline.bot/joining-replit", ""},
	{"yylx", "鱼鱼连线", "relay", "endpoint", "只填你从服务商后台核对过的 OpenAI 兼容地址和该站签发的 API Key。", "https://yylx.io", ""},
	{"aigocode", "AIGoCode", "relay", "endpoint", "只填你从服务商后台核对过的 OpenAI 兼容地址和该站签发的 API Key。", "https://www.aigocode.net", ""},
	{"typesafe-jev", "TypeSafe Jev", "official", "unavailable", "这是模型路由决策接口，不是普通 Chat 或 Responses API；GenFuse 尚未接入。", "https://typesafe.ai", ""},
	{"vercel-jev", "Jev · Vercel AI Gateway", "relay", "unavailable", "这是专用决策接口；常规生成请选择 Vercel AI Gateway。", "https://vercel.com/ai-gateway/models/jev", ""},
	{"cloudflare-ai", "Cloudflare Workers AI", "relay", "endpoint", "填入带你自己账号 ID 的 Workers AI OpenAI 兼容根地址和 Workers AI API Token。只支持上游兼容的接口。", "https://developers.cloudflare.com/workers-ai/configuration/open-ai-compatibility/", "https://api.cloudflare.com/client/v4/accounts/ACCOUNT_ID/ai/v1"},
	{"cloudflare-jev", "Cloudflare Workers AI · Jev, Clef", "relay", "unavailable", "Jev 和 Clef 使用专用决策接口；常规聊天另选 Cloudflare Workers AI。", "https://developers.cloudflare.com/ai/models/typesafe/jev/", ""},
	{"bailian-decision", "Bailian Decision Model", "official", "unavailable", "使用 Decide 接口，不当成聊天模型转发。", "https://help.aliyun.com/zh/model-studio/decision-model-api", ""},
	{"qwen-decision", "Qwen Decision Model", "official", "unavailable", "使用 Decide 接口，不当成聊天模型转发。", "https://www.qianwenai.com/models/decision-model", ""},
	{"ark-decision", "Volcengine Ark Decision", "official", "unavailable", "使用 Decide 接口；常规生成请选火山方舟 API。", "https://www.volcengine.com/product/ark", ""},
	{"perplexity-decision", "Perplexity Decider", "official", "unavailable", "使用 Decide 接口；常规生成请选 Perplexity Orchestrator 或 Sonar。", "https://docs.perplexity.ai/docs/decisions/decisions", ""},
	{"gpustack", "GPUStack", "local", "endpoint", "填写自己的 GPUStack OpenAI 兼容根地址和 API Key；本机可用回环 HTTP，远程使用可信 HTTPS。", "https://docs.gpustack.ai/2.3/user-guide/api-key-management/", "http://127.0.0.1/v1"},
	{"remote-magpie", "Remote magpie", "remote", "endpoint", "仅用于你获准访问的 HTTPS OpenAI 兼容地址和该服务给你的 API Key；不导入另一台电脑的账户或路由。", "https://github.com/yetone/magpie", "https://你的受信任网关/v1"},
	{"claude-subscription", "Claude · 订阅登录", "identity", "unavailable", "未接入 Claude 网页或 Claude Code 订阅授权；API 调用请选择 Anthropic Claude，填写 Anthropic API Key。", "https://platform.claude.com/", ""},
	{"chatgpt-subscription", "ChatGPT · 订阅登录", "identity", "unavailable", "GenFuse 不接入 ChatGPT Plus/Codex 登录或订阅额度；请选择 OpenAI，填写单独计费的 OpenAI API Key。", "https://platform.openai.com/", ""},
	{"copilot-subscription", "GitHub Copilot", "identity", "unavailable", "GenFuse 没有获准的 Copilot 网关授权流程，不读取编辑器或 GitHub 登录凭据。", "https://docs.github.com/en/copilot", ""},
	{"workbuddy-cn", "WorkBuddy", "identity", "unavailable", "这是客户端账号，不是通用模型 API Key；支持自定义模型的 WorkBuddy 可在 GenFuse 的「客户端接入」中配置。", "", ""},
	{"workbuddy-global", "WorkBuddy 国际版", "identity", "unavailable", "未接入订阅登录。客户端若支持自定义 API，可使用「客户端接入」生成的配置。", "", ""},
	{"gemini-cli", "Gemini CLI", "identity", "unavailable", "GenFuse 不读取 Gemini CLI 的登录凭据；网关使用 Google Gemini 条目的 Gemini API Key。", "https://ai.google.dev/gemini-api/docs/api-key", ""},
	{"magpie-plugins", "Magpie 登录插件", "identity", "unavailable", "Magpie 的第三方插件不是 GenFuse 插件，不读取其令牌、不运行其代码。", "https://github.com/yetone/magpie", ""},
	{"chatgpt-dot", "ChatGPT Dot · 插件", "identity", "unavailable", "不把 ChatGPT Dot 对话或网页登录包装成上游 API。", "", ""},
}

var optionalLocalKeys = map[string]bool{"ollama": true, "lmstudio": true, "omlx": true, "mlx-serve": true, "llama-cpp": true}
var documentedResponses = map[string]bool{"openai": true, "kimi": true, "doubao": true, "grok": true, "meta": true, "groq": true, "bedrock": true, "bedrock-mantle": true, "vercel": true, "opencode-zen": true}
