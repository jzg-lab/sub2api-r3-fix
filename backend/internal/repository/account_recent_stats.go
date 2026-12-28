package repository

import (
	"context"
	"errors"
	"strconv"
	"strings"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/redis/go-redis/v9"
)

var recordAccountAttemptScript = redis.NewScript(trialStatsLua + `
local now = tonumber(ARGV[1])
local bucket = math.floor(now / 60)
local times = redis.call('HMGET', KEYS[1], 'at', 'queue_at')
local last, queued = tonumber(times[1] or '0'), tonumber(times[2] or '0')
local latest = math.floor(math.max(last, queued) / 60)
if bucket < latest - 9 then return 0 end
if bucket > latest then
  for _, field in ipairs(redis.call('HKEYS', KEYS[1])) do
    local minute = tonumber(string.match(field, '^(%d+):') or '')
    if minute and minute <= bucket - 10 then redis.call('HDEL', KEYS[1], field) end
  end
end
local prefix = tostring(bucket) .. ':'
local kind = ARGV[6]
if kind ~= '' then redis.call('HINCRBY', KEYS[1], prefix .. kind, 1) end
if kind == 'queue' then
  if now > queued then redis.call('HSET', KEYS[1], 'queue_at', ARGV[1]) end
  redis.call('EXPIRE', KEYS[1], 660)
  return 1
end
local success = tonumber(ARGV[2])
redis.call('HINCRBY', KEYS[1], prefix .. (success == 1 and 's' or 'f'), 1)
if success == 1 then
  redis.call('HINCRBY', KEYS[1], prefix .. 'r', ARGV[3])
  redis.call('HINCRBY', KEYS[1], prefix .. 'i', ARGV[4])
  if ARGV[7] == '1' and tonumber(ARGV[4]) > 0 then
    redis.call('HINCRBY', KEYS[1], prefix .. 'w', 1)
    redis.call('HINCRBY', KEYS[1], prefix .. 'wr', ARGV[3])
    redis.call('HINCRBY', KEYS[1], prefix .. 'wi', ARGV[4])
  end
  if tonumber(ARGV[5]) >= 0 then
    redis.call('HINCRBY', KEYS[1], prefix .. 't', ARGV[5])
    redis.call('HINCRBY', KEYS[1], prefix .. 'n', 1)
  end
end
if now >= last then
  if success == 1 or now - last >= 60 then
    redis.call('HSET', KEYS[1], 'streak', 1 - success)
  else
    redis.call('HINCRBY', KEYS[1], 'streak', 1)
  end
  redis.call('HSET', KEYS[1], 'at', ARGV[1])
end
redis.call('EXPIRE', KEYS[1], 660)
` + recordTrialLua + `
return 1
`)

func accountRecentStatsKey(id int64) string { return "account:recent:" + strconv.FormatInt(id, 10) }

func (c *gatewayCache) RecordAccountAttempt(ctx context.Context, id int64, observation service.AccountAttemptObservation, now time.Time) error {
	if id <= 0 {
		return nil
	}
	success, ttft := 0, -1
	if observation.Success {
		success = 1
	}
	if observation.FirstTokenMs != nil {
		ttft = max(-1, *observation.FirstTokenMs)
	}
	keys := make([]string, 1, 2)
	keys[0] = accountRecentStatsKey(id)
	if !observation.SkipTrial && observation.FailureKind != service.AccountQueueRejected {
		keys = append(keys, trialStatsKey(id))
	}
	var tag string
	if f := observation.Followup; f != nil && f.GroupID > 0 && f.UserID > 0 {
		tag = followupBucketKey(f.GroupID, id, f.UserID, f.Model, now)
	}
	return recordAccountAttemptScript.Run(ctx, c.rdb, keys, now.Unix(), success, max(0, observation.CacheReadTokens), max(0, observation.InputTokens), ttft, observation.FailureKind, observation.Followup != nil, tag).Err()
}

func (c *gatewayCache) GetAccountRecentStats(ctx context.Context, ids []int64, now time.Time) (map[int64]service.AccountRecentStats, error) {
	window, _, err := c.GetAccountRoutingStats(ctx, ids, now, service.AccountRoutingRule{WindowMinutes: 10}, 0)
	return window, err
}

// The default scorer and group rules share one pipeline, even for shorter windows.
func (c *gatewayCache) GetAccountRoutingStats(ctx context.Context, ids []int64, now time.Time, rule service.AccountRoutingRule, groupID int64) (window, recent map[int64]service.AccountRecentStats, err error) {
	minutes := rule.WindowMinutes
	window = make(map[int64]service.AccountRecentStats, len(ids))
	recent = window
	if minutes != 10 {
		recent = make(map[int64]service.AccountRecentStats, len(ids))
	}
	pipe := c.rdb.Pipeline()
	commands := make(map[int64]*redis.MapStringStringCmd, len(ids))
	for _, id := range ids {
		if id > 0 {
			if _, found := commands[id]; !found {
				commands[id] = pipe.HGetAll(ctx, accountRecentStatsKey(id))
			}
		}
	}
	if len(commands) == 0 {
		return window, recent, nil
	}
	var history *redis.Cmd
	var keys []string
	var args []any
	if rule.TrialEnabled {
		if !rule.CacheFilter.Enabled {
			groupID = 0
		}
		keys = make([]string, 1, len(ids)+1)
		keys[0] = accountCacheFilterAdjustmentKey(groupID)
		args = make([]any, 3, len(ids)+3)
		args[0], args[1], args[2] = now.Unix()/60, groupID, minutes
		for _, id := range ids {
			keys = append(keys, trialStatsKey(id))
			args = append(args, id)
		}
		history = readTrialStats.EvalSha(ctx, pipe, keys, args...)
	}
	if _, err := pipe.Exec(ctx); err != nil {
		if history == nil || !redis.HasErrorPrefix(err, "NOSCRIPT") {
			return nil, nil, err
		}
		history = readTrialStats.Eval(ctx, c.rdb, keys, args...)
	}
	end := now.Unix() / 60
	for id, command := range commands {
		fields := command.Val()
		stat := service.AccountRecentStats{}
		// A short quality window must not end a longer trial cooldown early.
		if at, _ := strconv.ParseInt(fields["at"], 10, 64); at > now.Unix()-600 && at <= now.Unix() {
			stat.LastObservedAt = at
			stat.ConsecutiveFailures, _ = strconv.ParseInt(fields["streak"], 10, 64)
		}
		if raw := fields["queue_at"]; raw != "" {
			if at, _ := strconv.ParseInt(raw, 10, 64); at > now.Unix()-600 && at <= now.Unix() {
				stat.LastQueueRejectedAt = at
			}
		}
		full := stat
		for field, raw := range fields {
			minuteRaw, name, ok := strings.Cut(field, ":")
			if !ok {
				continue
			}
			minute, err := strconv.ParseInt(minuteRaw, 10, 64)
			if err != nil || minute <= end-10 || minute > end {
				continue
			}
			value, err := strconv.ParseInt(raw, 10, 64)
			if err != nil || value < 0 {
				continue
			}
			if minute > end-int64(minutes) {
				addRecentStat(&stat, name, value)
			}
			if minutes != 10 {
				addRecentStat(&full, name, value)
			}
		}
		window[id] = stat
		if minutes != 10 {
			recent[id] = full
		}
	}
	if history != nil {
		totals, err := history.Int64Slice()
		if err != nil {
			return nil, nil, err
		}
		const fields = 7
		if len(totals) != fields*len(ids) {
			return nil, nil, errors.New("incomplete route sample counts")
		}
		for i, id := range ids {
			if id <= 0 {
				continue
			}
			row := totals[fields*i:]
			stat := window[id]
			stat.TrialAttempts, stat.TrialFollowups = row[0], row[1]
			stat.FollowupSamples, stat.FollowupReadTokens, stat.FollowupInputTokens = row[2], row[3], row[4]
			stat.FilteredFollowups, stat.LastFollowupAt = row[5], row[6]
			window[id] = stat
		}
	}
	return window, recent, nil
}

func addRecentStat(stat *service.AccountRecentStats, name string, value int64) {
	switch name {
	case service.AccountQueueRejected:
		stat.QueueRejected += value
	case service.AccountUpstream429:
		stat.Upstream429 += value
	case service.AccountStreamFailure:
		stat.StreamFailures += value
	case service.AccountTimeout:
		stat.Timeouts += value
	case "s":
		stat.Successes += value
	case "f":
		stat.Failures += value
	case "r":
		stat.CacheReadTokens += value
	case "i":
		stat.InputTokens += value
	case "w":
		stat.FollowupSamples += value
	case "wr":
		stat.FollowupReadTokens += value
	case "wi":
		stat.FollowupInputTokens += value
	case "t":
		stat.TTFTSumMs += value
	case "n":
		stat.TTFTCount += value
	}
}
