# 企业合作数据接口

企业可以把自己的消费凭证同步到本地，按客户、项目或订单核算成本。所有接口都是只读 GET。一个数据密钥只对应一家企业，服务器按密钥识别账号，客户端不传站内用户 ID。

## 接入

1. 由管理员在「企业合作」开启只读数据接口。企业账号登录后，在「企业合作 → 开放 API」生成数据密钥。密钥以 `sk-data-` 开头，明文只展示一次。
2. 复制页面显示的接口根地址。下面的示例使用 `BASE` 和 `DATA_KEY` 两个环境变量，请在企业服务器上配置，使用 HTTPS。请勿把密钥放入客户端、URL、代码仓库或请求日志。
3. 先读取账户和价格，再按游标同步消费与充值。模型调用继续使用所属分组的调用密钥。数据密钥没有调用模型、修改账号、充值或管理密钥的权限。

```sh
BASE='https://your-domain.example/api/v1/partner'
curl -fsS -H "Authorization: Bearer $DATA_KEY" "$BASE/account"
curl -fsS -H "Authorization: Bearer $DATA_KEY" "$BASE/pricing"
curl -fsS -H "Authorization: Bearer $DATA_KEY" "$BASE/keys?cursor=0&limit=100"
curl -fsS -H "Authorization: Bearer $DATA_KEY" "$BASE/usage?cursor=0&limit=100"
curl -fsS -H "Authorization: Bearer $DATA_KEY" "$BASE/credits?cursor=0&limit=100"
curl -fsS -G -H "Authorization: Bearer $DATA_KEY" "$BASE/usage/summary" \
  --data-urlencode 'start=2026-12-01T00:00:00+08:00' \
  --data-urlencode 'end=2026-12-02T00:00:00+08:00'
```

正常响应中读取 `data`。金额单位为站内额度，和页面显示的余额一致。合作方自行决定面向终端客户的售价。

| 相对路径 | data 的主要字段 | 用途 |
| --- | --- | --- |
| `/account` | `user_id`、`name`、`created_at`、`balance`、`frozen_balance`、`bonus_rate`、`api_enabled`、`has_token`、`groups[]` | 当前可用余额、冻结余额、赠金百分比、授权分组的 `id`、`name` 和常规倍率 `rate_multiplier` |
| `/pricing` | `unit`、`token_unit`、`groups[].models[]` | 当前可用模型、计费基价、生效倍率和倍率后价格 |
| `/keys` | 每项有 `id`、`name`、`status`、`group_id`、`quota`、`quota_used`、`expires_at` | 自有调用密钥的当前状态与额度。无密钥明文，不含已删除密钥。定期从 0 重新拉取以更新存量记录 |
| `/usage` | 每项有 `id`、`settled_at`、`requested_at`、`request_id`、`api_key_id`、`group_id`、`model`、`actual_cost`、`rate_multiplier` 等 | 按结算顺序同步消费凭证 |
| `/usage/summary` | `requests`、`actual_cost`、`input_tokens`、`output_tokens`、`cache_creation_tokens`、`cache_read_tokens`、`image_count`、`video_count` | 指定时段的凭证数、实际扣费合计和用量 |
| `/credits` | 每项有 `id`、`created_at`、`kind`、`order_id`、`amount`、`bonus` | 充值本金、赠金和退款冲正。无在线订单时 `order_id` 为空 |

## 本地同步与核对

- `/usage`、`/credits`、`/keys` 返回 `data.items` 及字符串 `data.next_cursor`。首次请求 `cursor=0`，按 ID 升序返回大于游标的条目。每页 `limit` 默认 100，允许 1 至 500。ID 不保证连续。空页保留传入的游标。
- 消费和充值分开保存进度。以「账号、接口、条目 ID」作为唯一键，写入本地数据和更新游标在同一个事务完成。请求失败时保留旧游标。少于一页时可稍后再查，避免持续空轮询。不同筛选条件不能共用游标。持续增量同步建议不带日期限制，这样异步任务稍后结算也能收到。
- `/usage`、`/credits` 和 `/usage/summary` 接受 `start` 和 `end`。使用带时区的 RFC 3339 时间，含起点，不含终点。消费按 `settled_at`，充值按 `created_at`。汇总默认最近 24 小时，最长 31 × 24 小时。查自然日时显式传入当天和次日的零点。时区中的 `+` 需 URL 编码。
- `/usage` 与 `/usage/summary` 还支持精确匹配 `model`、`group_id`、`api_key_id`、`external_user_id`、`external_project_id`、`external_order_id`。多个条件同时生效。
- `balance`、`actual_cost`、`amount`、`bonus` 使用十进制字符串，消费和入账按 8 位小数记录。请用十进制数累加，用同一时段、同一过滤条件的汇总核对。真实扣款以逐笔 `actual_cost` 为准。记录中的 `total_cost`、输入输出与缓存分项、请求类型、首字耗时、图片及视频规格等可用于明细分析，部分字段只在适用时出现。不要再对实际扣款乘倍率。批量任务按结算凭证统计，请求次数与图片张数可以不同。
- `online` 在线充值按下单时的固定比例加赠，`card` 余额码按兑换时的比例加赠，`admin` 管理员加款无赠金，`refund` 按原单冲正。每项余额影响为 `amount + bonus`，退款可为负数。例，入账本金 100、比例 25%，余额增加 125，按原单退回 40% 时本金为 -40、赠金为 -10。冻结中的额度、解冻和其他人工调账可能造成当前可用余额与已结算合计的差额。`/credits` 仅覆盖上述充值与退款事件。

## 关联自己的客户和订单

模型请求可选附带下列请求头，后续在消费凭证里读取同名含义的字段。每个请求头最多一次，值为 1 到 128 个英文字母、数字、点、下划线、冒号或连字符。请使用内部编号，避免个人信息。它们只用于对账，不提供调用幂等保证。

| 模型请求头 | 消费查询字段 | 示例 |
| --- | --- | --- |
| `X-External-User-ID` | `external_user_id` | `u-138` |
| `X-External-Project-ID` | `external_project_id` | `agent-2` |
| `X-External-Order-ID` | `external_order_id` | `order-782` |

```sh
curl -fsS -H "Authorization: Bearer $DATA_KEY" \
  "$BASE/usage?external_project_id=agent-2&external_user_id=u-138&cursor=0"
```

## 价格与异常处理

`/pricing` 仅列出有可用模型的授权分组。组内 `rate_multiplier` 为常规倍率，`peak_enabled`、`peak_start`、`peak_end`、`peak_multiplier` 描述高峰规则。查看模型的 `base_price`、`effective_multiplier` 与 `final_price`。计费基价是平台设置的消费单价。生效倍率考虑当前时段及适用的媒体规则。

按 `billing_mode` 区分用量。Token 单价以单个 Token 为单位，换算每百万 Token 时乘 1,000,000。按次或媒体档位读 `per_request_price` 和 `intervals`，结合 `long_context_basis`、`time_pricing` 与推理倍率等条件使用。空价格表示无可展示值，零价格表示该项为零。价格是查询时的快照，不能用于重算历史订单。可以保存上次响应的 `ETag` 并传入 `If-None-Match`，未变化返回 304 和空响应体。

参数错误返回 400。遇到 401 检查密钥是否被更换、撤销，授权是否关闭，账号是否暂停。403 表示访问受限。遇到 429 或暂时性服务错误请退避重试，保留当前同步进度。更换或撤销密钥、关闭数据授权都会使旧密钥失效。只暂停企业再恢复时，未撤销的原密钥可以继续使用。
