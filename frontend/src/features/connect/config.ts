import { buildCcSwitchImportDeeplink, CC_SWITCH_USAGE_SCRIPT } from '@/utils/ccswitchImport'

export type Client = 'claude' | 'claude-desktop' | 'codex' | 'dsh'
export const clients: Record<Client, string> = {
  claude: 'Claude Code',
  'claude-desktop': 'Claude Desktop',
  codex: 'Codex',
  dsh: 'DeepSeek Harness'
}
export function importLink(client: Client, baseUrl: string, providerName: string, apiKey: string, model: string) {
  return buildCcSwitchImportDeeplink({
    baseUrl,
    providerName,
    apiKey,
    platform: client === 'codex' ? 'openai' : 'anthropic',
    target: client === 'claude-desktop' || client === 'dsh' ? client : undefined,
    clientType: 'claude',
    usageScript: CC_SWITCH_USAGE_SCRIPT,
    model: client === 'codex' || client === 'dsh' ? model : undefined
  })
}

export interface Snippet {
  title: string
  code: string
  secret?: boolean
}
function environment(values: Record<string, string>): Snippet[] {
  return [
    {
      title: 'Shell',
      secret: true,
      code: Object.entries(values)
        .map(([name, value]) => 'export ' + name + "='" + value.replace(/'/g, "'\"'\"'") + "'")
        .join('\n')
    },
    {
      title: 'PowerShell',
      secret: true,
      code: Object.entries(values)
        .map(([name, value]) => '$env:' + name + " = '" + value.replace(/'/g, "''") + "'")
        .join('\n')
    }
  ]
}

export function manual(client: Client, base: string, token: string, model: string): Snippet[] {
  switch (client) {
    case 'claude': {
      const env = { ANTHROPIC_BASE_URL: base, ANTHROPIC_AUTH_TOKEN: token }
      return [
        ...environment(env),
        { title: '~/.claude/settings.json', secret: true, code: JSON.stringify({ env }, null, 2) }
      ]
    }
    case 'claude-desktop':
      return [{ title: 'Claude Desktop', secret: true, code: 'Base URL: ' + base + '\nAPI Key: ' + token }]
    case 'codex':
      return [
        {
          title: '~/.codex/config.toml',
          code: `model_provider = "sub2api"
model = ${JSON.stringify(model)}

[model_providers.sub2api]
name = "Sub2API"
base_url = ${JSON.stringify(base + '/v1')}
wire_api = "responses"
env_key = "OPENAI_API_KEY"`
        },
        ...environment({ OPENAI_API_KEY: token })
      ]
    case 'dsh':
      return environment({ OPENAI_BASE_URL: base + '/v1', OPENAI_API_KEY: token, MODEL: model })
  }
}
