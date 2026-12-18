// Retain existing bookmarks and saved sidebar positions after the two embeds are removed.
export const nativeTools = [
  { path: '/online', titleKey: 'nav.online', previous: '/custom/8881b6f0b7a0b4dd' },
  { path: '/token-ranking', titleKey: 'nav.tokenRanking', previous: '/custom/7e4ad99c57d3588a' }
] as const

export const guides = [
  { path: '/connect/cc-switch', name: 'CC Switch', client: 'cc', icon: 'swap' },
  { path: '/connect/claude-code', name: 'Claude Code / Desktop', client: 'claude', icon: 'sparkles' },
  { path: '/connect/codex', name: 'Codex', client: 'codex', icon: 'terminal' },
  { path: '/connect/deepseek-harness', name: 'DeepSeek Harness', client: 'dsh', icon: 'cpu' }
] as const
