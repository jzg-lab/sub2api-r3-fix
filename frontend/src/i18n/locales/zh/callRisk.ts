export default {
  interval: '首末调用区间 · 中间可能有空档', alsoShared: '同一批账号在近 30 分钟也触发了共用出口观察，已合并展示。',
  title: '调用异常', description: '识别跨账号集中使用，结合邀请关系复核活动奖励。',
  all: '全站调用', activity: '活动福利', allGroups: '全部分组', allCampaigns: '全部期次',
  window: '近 24 小时', updated: '更新于 {time}', refresh: '刷新', retry: '重新加载',
  summary: '调用概览', priority: '优先复核', watching: '观察中', flagged: '涉及账号', covered: '可信出口覆盖率',
  clusters: '邀请关系集中',
  flaggedHint: '共 {n} 个调用账号，已去重', observationHint: '共用出口 {shared} · 多出口 {spread}',
  usage: '{requests} 次调用 · {tokens} Token', sourceCount: '{n} 个可分析出口', sourceRatio: '{n} / {total} 次调用可分析',
  partial: '{n} 次调用缺少可信公网来源，可能来自旧日志、内网或代理配置。仅计入总量和占比分母。',
  proxy: '{n} 次调用集中到疑似公共代理，已排除关联判断。请先核对入口代理链。',
  queue: '预警列表', allSignals: '全部预警', onlyPriority: '优先复核', onlyWatch: '观察中',
  invite_cluster: '同一邀请人下集中调用', shared_source: '多个账号共用出口', many_sources: '单账号频繁切换出口',
  source: '出口 {tag}', user: '用户 #{id}', invitedBy: '邀请人 #{id}', campaign: '活动 #{id}',
  accounts: '{n} 个账号', networks: '{n} 个出口', group: '分组', period: '活动期次',
  selected: '核查详情', amount: '24 小时关联用量', recent: '最近调用', requests: '24 小时有效调用',
  evidence: '调用时间与占比', shares: '占比按近 24 小时该出口用量占账号总量计算。按最近调用排序，时间为北京时间。',
  periodHint: '这里仅统计本期。使用记录可能含同组其他期次，处理前请点「查看奖励」核对。',
  accountBreakdown: '{keys} 把 Key · {calls} 次有效调用 · 近 30 分钟 {recent} 次',
  tokenRatio: '{used} / {total} Token', logs: '使用记录', review: '查看奖励', campaignCalls: '本期调用', link: '调用预警',
  why: {
    invite_cluster: '近 24 小时，同一期、同一邀请人下至少 3 位受邀人共用出口，每人至少 5 次有效调用，且该出口占本人本期用量至少 80%。',
    shared_source: '近 30 分钟，同一出口至少有 3 个不同账号调用。一个账号使用多把 Key 只计一次。',
    many_sources: '近 30 分钟，同一账号使用至少 4 个出口，每个出口至少有 2 次有效调用。'
  },
  next: {
    invite_cluster: '先看账号切换时间，再核对邀请人与各人的奖励明细。确认异常后，可在发放记录里逐笔处理。',
    shared_source: '办公室、校园和共享代理可能共用出口。结合调用时段和账号关系核查。',
    many_sources: '请排查移动网络切换、企业代理和多台开发设备。仅凭出口数量无法认定共享。'
  },
  rules: '判断规则', limits: '只读预警，不会自动封禁、冻结或扣款。有效调用指用量大于 0 的记录。出口标签每天更新，不能证明同一设备或同一个人。日志异步写入，可能略有延迟。',
  noTraffic: '近 24 小时没有调用记录', noTrafficHint: '可更换分组或期次。已有但尚未写入日志的调用稍后可查。',
  noCoverage: '暂无可分析的公网来源', noCoverageHint: '本机回环或内网流量无法用于识别共用出口。请检查可信代理配置，并在产生新调用后刷新。',
  quiet: '暂未发现符合条件的调用', quietHint: '试运行阈值只提供核查线索，低频或分散使用可能不会触发。',
  noMatch: '这个分类暂时没有预警', loading: '正在核对调用记录…', error: '暂时无法加载调用预警，请稍后重试。',
  narrow: '关联数量过多，请按分组或活动缩小范围。', truncated: '共 {total} 条，优先展示前 {shown} 条。可缩小范围继续查看。',
  missingOptions: '部分筛选项加载失败，仍可查看当前结果。', missingCampaign: '当前期次不可用，请选择其他活动。'
}
