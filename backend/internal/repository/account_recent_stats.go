package repository

import (
	"context"
	"strconv"
	"strings"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/redis/go-redis/v9"
)

var recordAccountAttemptScript = redis.NewScript(recordRoutingLua + `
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
	keys := []string{accountRecentStatsKey(id)}
	f := observation.Followup
	warm := f != nil && !f.FirstTurn && observation.Success && observation.InputTokens > 0
	var sample []byte
	if !observation.SkipRouting {
		key := routingSamplesKey(id)
		keys = append(keys, key, key+":limit")
		sample = encodeRoutingSample(id, now, observation, warm, ttft)
	}
	return recordAccountAttemptScript.Run(ctx, c.rdb, keys, now.Unix(), success, max(0, observation.CacheReadTokens), max(0, observation.InputTokens), ttft, observation.FailureKind, warm, sample, defaultHistoryBytes, service.MaxRoutingMinutes*60).Err()
}

func (c *gatewayCache) GetAccountRecentStats(ctx context.Context, ids []int64, now time.Time) (map[int64]service.AccountRecentStats, error) {
	recent := make(map[int64]service.AccountRecentStats, len(ids))
	pipe := c.rdb.Pipeline()
	commands := make(map[int64]*redis.MapStringStringCmd, len(ids))
	for _, id := range ids {
		if id > 0 {
			if _, found := commands[id]; !found {
				commands[id] = pipe.HGetAll(ctx, accountRecentStatsKey(id))
			}
		}
	}
	if _, err := pipe.Exec(ctx); err != nil {
		return nil, err
	}
	end := now.Unix() / 60
	for id, command := range commands {
		fields := command.Val()
		stat := service.AccountRecentStats{}
		if at, _ := strconv.ParseInt(fields["at"], 10, 64); at > now.Unix()-600 && at <= now.Unix() {
			stat.LastObservedAt = at
			stat.ConsecutiveFailures, _ = strconv.ParseInt(fields["streak"], 10, 64)
		}
		if raw := fields["queue_at"]; raw != "" {
			if at, _ := strconv.ParseInt(raw, 10, 64); at > now.Unix()-600 && at <= now.Unix() {
				stat.LastQueueRejectedAt = at
			}
		}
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
			addRecentStat(&stat, name, value)
		}
		recent[id] = stat
	}
	return recent, nil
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
