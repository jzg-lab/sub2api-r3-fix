export default {
  interval: 'First to last call · May include gaps', alsoShared: 'This group also matched the 30-minute shared-origin rule. The two alerts are combined.',
  title: 'Call alerts', description: 'Review shared network activity and referrals across accounts.',
  all: 'All calls', activity: 'Campaign rewards', allGroups: 'All groups', allCampaigns: 'All campaigns',
  window: 'Last 24 hours', updated: 'Updated {time}', refresh: 'Refresh', retry: 'Retry',
  summary: 'Call overview', priority: 'Priority review', watching: 'Watch', flagged: 'Accounts flagged', covered: 'Trusted origin coverage',
  clusters: 'Referral clusters',
  flaggedHint: 'Across {n} distinct accounts', observationHint: '{shared} shared origins · {spread} multi-origin alerts',
  usage: '{requests} calls · {tokens} tokens', sourceCount: '{n} eligible origins', sourceRatio: '{n} of {total} calls eligible',
  partial: '{n} calls have no trusted public origin. Historical logs, local traffic and proxy settings can cause gaps. These calls still count towards totals.',
  proxy: '{n} calls appear to pass through a common proxy. Check the ingress configuration. These calls are excluded from matching.',
  queue: 'Alerts', allSignals: 'All alerts', onlyPriority: 'Priority', onlyWatch: 'Watch',
  invite_cluster: 'Shared origin within a referral group', shared_source: 'Accounts sharing an origin', many_sources: 'Frequent origin changes',
  source: 'Origin {tag}', user: 'User #{id}', invitedBy: 'Inviter #{id}', campaign: 'Campaign #{id}',
  accounts: '{n} accounts', networks: '{n} origins', group: 'Group', period: 'Campaign',
  selected: 'Review details', amount: 'Associated usage (24h)', recent: 'Last call', requests: 'Metered calls (24h)',
  evidence: 'Call times and usage share', shares: 'Share of account usage at this origin over 24 hours, ordered by last call. All times are UTC+8.',
  periodHint: 'This alert covers one campaign. Usage records may include other campaigns in the same group. Check Review rewards before taking action.',
  accountBreakdown: '{keys} keys · {calls} metered calls · {recent} in 30 min',
  tokenRatio: '{used} / {total} tokens', logs: 'Usage records', review: 'Review rewards', campaignCalls: 'Campaign calls', link: 'Call alerts',
  why: {
    invite_cluster: 'In 24 hours, at least 3 people referred by one inviter in one campaign used the same origin. Each had at least 5 metered calls there and used at least 80% of their campaign tokens there.',
    shared_source: 'In 30 minutes, at least 3 accounts used one origin. Multiple keys on the same account count once.',
    many_sources: 'In 30 minutes, an account had at least 2 metered calls from each of at least 4 origins.'
  },
  next: {
    invite_cluster: 'Compare call times and check each reward. If misuse is confirmed, review grants individually in the campaign report.',
    shared_source: 'Offices, campuses and network proxies can share an origin. Check timings and account relationships.',
    many_sources: 'Check for mobile handoffs, company proxies and development devices. Multiple origins alone do not prove sharing.'
  },
  rules: 'How alerts work', limits: 'Alerts never trigger automatic blocks, freezes or charges. Metered calls have positive token usage. Origin labels change daily and do not identify a device or person. Logs can arrive late.',
  noTraffic: 'No calls in the last 24 hours', noTrafficHint: 'Try another group or campaign. Recent calls may still be pending.',
  noCoverage: 'No eligible public origins', noCoverageHint: 'Local or private traffic cannot identify shared origins. Check trusted proxies and refresh when new calls arrive.',
  quiet: 'No matching activity detected', quietHint: 'These rules are for review only. Infrequent or distributed usage may not trigger an alert.',
  noMatch: 'No alerts in this category', loading: 'Checking calls…', error: 'Could not load call alerts. Try again.',
  narrow: 'Too many associations. Narrow your search by group or campaign.', truncated: 'Showing the first {shown} of {total}. Filter to see more.',
  missingOptions: 'Some filters could not be loaded. Current results are still available.', missingCampaign: 'Campaign unavailable. Choose a different campaign.'
}
