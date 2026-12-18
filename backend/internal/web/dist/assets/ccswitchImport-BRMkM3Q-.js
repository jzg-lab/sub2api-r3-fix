function l(e){return`requires_openai_auth = false
experimental_bearer_token = ${JSON.stringify(e)}
http_headers = { "x-openai-actor-authorization" = "local-image-extension" }`}const r="gpt-6.1-sol",u="grok-4.5",g=`({
    request: {
      url: "{{baseUrl}}".replace(/\\/+$/, "").replace(/\\/v1$/, "") + "/v1/usage",
      method: "GET",
      headers: { "Authorization": "Bearer {{apiKey}}" }
    },
    extractor: function(response) {
      const remaining = response?.remaining ?? response?.quota?.remaining ?? response?.balance;
      const unit = response?.unit ?? response?.quota?.unit ?? "USD";
      return {
        isValid: response?.is_active ?? response?.isValid ?? true,
        remaining,
        unit
      };
    }
  })`;function t(e){const o=e.replace(/\/+$/,"");return o.endsWith("/v1")?o:`${o}/v1`}function i(e){return e.replace(/\/+$/,"")}function m(e,o,n){switch(e||"anthropic"){case"antigravity":return{app:o==="gemini"?"gemini":"claude",endpoint:`${n.replace(/\/+$/,"")}/antigravity`};case"openai":return{app:"codex",endpoint:i(n),model:r};case"composite":return o==="gemini"?{app:"gemini",endpoint:n}:o==="codex-http"||o==="codex-websocket"?{app:"codex",endpoint:i(n),model:r}:{app:"claude",endpoint:n};case"gemini":return{app:"gemini",endpoint:n};case"grok":return{app:"grokbuild",endpoint:t(n),model:u};default:return{app:"claude",endpoint:n}}}function f(e){const o=m(e.platform,e.clientType,e.baseUrl);e.target==="dsh"?(o.app="dsh",o.endpoint=t(e.baseUrl)):e.target==="claude-desktop"&&(o.app="claude-desktop"),e.model&&(o.model=e.model);const n=[["resource","provider"],["app",o.app],["name",e.providerName],["homepage",e.baseUrl],["endpoint",o.endpoint],["apiKey",e.apiKey],["configFormat","json"],["usageEnabled","true"],["usageScript",btoa(e.usageScript)],["usageAutoInterval","30"]];if(o.model&&n.splice(2,0,["model",o.model]),o.app==="codex"){const a=e.clientType==="codex-http"||e.clientType==="codex-websocket"?`supports_websockets = ${e.clientType==="codex-websocket"}
`:"",s=`model_provider = "sub2api"
model = ${JSON.stringify(o.model)}
web_search = "live"

[model_providers.sub2api]
name = "Sub2API"
base_url = ${JSON.stringify(o.endpoint)}
wire_api = "responses"
${a}${l(e.apiKey)}
`,p=JSON.stringify({config:s}),c=new TextEncoder().encode(p);n.push(["config",btoa(Array.from(c,d=>String.fromCharCode(d)).join(""))])}return`ccswitch://v1/import?${new URLSearchParams(n).toString()}`}export{g as C,r as O,l as a,f as b};
