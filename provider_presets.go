package main

// Provider presets were cross-checked against magpie 78c398a (MIT).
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
}

type providerReference struct {
	Name string `json:"name"`
	Note string `json:"note"`
	Docs string `json:"docs"`
}

var otherProviderReferences = []providerReference{
	{"Google Vertex AI", "需要项目绑定和 Google Cloud 身份", "https://docs.cloud.google.com/gemini-enterprise-agent-platform/models"},
	{"Qwen", "新工作区可能要求地域专属地址，使用兼容接口可手动添加", "https://modelstudio.console.alibabacloud.com"},
	{"Qwen (China)", "新工作区可能要求地域专属地址，使用兼容接口可手动添加", "https://bailian.console.aliyun.com"},
	{"Qwen Cloud", "需要按地区填写工作区，使用兼容接口可手动添加", "https://docs.qwencloud.com/developer-guides/getting-started/regions"},
	{"Azure OpenAI", "需要填写专属资源地址；使用 v1 兼容接口可手动添加", "https://ai.azure.com"},
	{"ClinePass", "未接入其账户登录", "https://docs.cline.bot/getting-started/clinepass"},
	{"AiHubMix", "未核验非标准中转的官方接口文档", "https://aihubmix.com"},
	{"鱼鱼连线", "未核验非标准中转的官方接口文档", "https://yylx.io"},
	{"AIGoCode", "未核验非标准中转的官方接口文档", "https://www.aigocode.net/invite/MAGPIE"},
	{"TypeSafe Jev", "该预设使用专用协议", "https://typesafe.ai"},
	{"Jev · Vercel AI Gateway", "该预设使用 Decide 接口", "https://vercel.com/ai-gateway/models/jev"},
	{"Cloudflare Workers AI · Jev, Clef", "需要 Cloudflare 帐户 ID 和专用协议", "https://developers.cloudflare.com/ai/models/typesafe/jev/"},
	{"Bailian Decision Model", "该预设使用 Decide 接口", "https://help.aliyun.com/zh/model-studio/decision-model-api"},
	{"Qwen Decision Model", "该预设使用 Decide 接口", "https://www.qianwenai.com/models/decision-model"},
	{"Volcengine Ark Decision", "该预设使用 Decide 接口", "https://www.volcengine.com/product/ark"},
	{"Perplexity Decider", "该预设使用 Decide 接口", "https://docs.perplexity.ai/docs/decisions/decisions"},
	{"GPUStack", "需要填写自己的部署地址", ""},
	{"Remote magpie", "没有固定地址，可手动添加兼容入口", ""},
}

var optionalLocalKeys = map[string]bool{"ollama": true, "lmstudio": true, "omlx": true, "mlx-serve": true, "llama-cpp": true}
var documentedResponses = map[string]bool{"openai": true, "kimi": true, "doubao": true, "grok": true, "meta": true, "groq": true, "bedrock": true, "bedrock-mantle": true, "vercel": true, "opencode-zen": true}
