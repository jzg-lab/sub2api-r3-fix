package repository

import (
	"context"
	"encoding/binary"
	"errors"
	"strconv"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/redis/go-redis/v9"
)

// Fixed-width rows let GETRANGE return exactly the last N events in one buffer.
// Layout: result, unix seconds, TTFT (-1 if untimed), cache read, input, exclusion tag.
const (
	sampleBytes         = 1 + 5*8
	defaultHistoryBytes = service.DefaultRoutingRequests * sampleBytes
)

func routingSamplesKey(id int64) string { return "account:routing:v1:" + strconv.FormatInt(id, 10) }

// Append inside the existing observation script. Trim in batches, not on each write.
const recordRoutingLua = `
if KEYS[2] then
  local n = redis.call('APPEND', KEYS[2], ARGV[8])
  if n >= 2*ARGV[9] then
    local limit = tonumber(redis.call('GET', KEYS[3]) or ARGV[9])
    if n >= 2*limit then
      redis.call('SET', KEYS[2], redis.call('GETRANGE', KEYS[2], -limit, -1))
    end
  end
  redis.call('EXPIRE', KEYS[2], ARGV[10])
end
`

// Shared accounts retain enough history for the largest active group window.
const extendRoutingHistory = `
for _, k in ipairs(KEYS) do
  local old = tonumber(redis.call('GET', k) or 0)
  if old < tonumber(ARGV[1]) or (old == tonumber(ARGV[1]) and redis.call('TTL', k) < tonumber(ARGV[2])/2) then
    redis.call('SET', k, ARGV[1], 'EX', ARGV[2])
  end
end
return 1
`

func encodeRoutingSample(id int64, now time.Time, o service.AccountAttemptObservation, warm bool, ttft int) []byte {
	kind := byte('f')
	switch {
	case o.FailureKind == service.AccountQueueRejected:
		kind = 'q'
	case warm:
		kind = 'w'
	case o.Success:
		kind = 's'
	case o.FailureKind == service.AccountUpstream429:
		kind = 'r'
	case o.FailureKind == service.AccountStreamFailure:
		kind = 'b'
	case o.FailureKind == service.AccountTimeout:
		kind = 't'
	}
	var tag uint64
	if f := o.Followup; f != nil && f.GroupID > 0 && f.UserID > 0 {
		tag = cacheSampleTag(f.GroupID, id, f.UserID, f.Model, now)
	}
	buf := make([]byte, sampleBytes)
	buf[0] = kind
	binary.LittleEndian.PutUint64(buf[1:], uint64(now.Unix()))
	binary.LittleEndian.PutUint64(buf[9:], uint64(ttft))
	binary.LittleEndian.PutUint64(buf[17:], uint64(max(0, o.CacheReadTokens)))
	binary.LittleEndian.PutUint64(buf[25:], uint64(max(0, o.InputTokens)))
	binary.LittleEndian.PutUint64(buf[33:], tag)
	return buf
}

func (c *gatewayCache) GetAccountRoutingStats(ctx context.Context, ids []int64, now time.Time, r service.AccountRoutingRule, groupID int64) (map[int64]service.AccountRecentStats, error) {
	width := r.WindowRequests * sampleBytes
	if width <= 0 || r.WindowMinutes <= 0 {
		return nil, errors.New("invalid routing window")
	}
	pipe := c.rdb.Pipeline()
	cmds := make([]*redis.StringCmd, len(ids))
	var limits, filters []string
	if groupID > 0 && r.CacheFilter.Enabled {
		filters = make([]string, 1, len(ids)+1)
		filters[0] = "__window_minutes"
	}
	for i, id := range ids {
		key := routingSamplesKey(id)
		cmds[i] = pipe.GetRange(ctx, key, -int64(width), -1)
		if width > defaultHistoryBytes {
			limits = append(limits, key+":limit")
		}
		if filters != nil {
			filters = append(filters, strconv.FormatInt(id, 10))
		}
	}
	if len(limits) != 0 {
		pipe.Eval(ctx, extendRoutingHistory, limits, width, service.MaxRoutingMinutes*60)
	}
	var snapshot *redis.SliceCmd
	if filters != nil {
		snapshot = pipe.HMGet(ctx, accountCacheFilterAdjustmentKey(groupID), filters...)
	}
	if _, err := pipe.Exec(ctx); err != nil {
		return nil, err
	}
	var exclusions []any
	if snapshot != nil && snapshot.Val()[0] == strconv.Itoa(r.WindowMinutes) {
		exclusions = snapshot.Val()[1:]
	}
	stats := make(map[int64]service.AccountRecentStats, len(ids))
	for i, cmd := range cmds {
		data, err := cmd.Bytes()
		if err != nil {
			return nil, err
		}
		if len(data)%sampleBytes != 0 {
			return nil, errors.New("incomplete routing sample")
		}
		var tags string
		if exclusions != nil {
			tags, _ = exclusions[i].(string)
		}
		stats[ids[i]] = routingSampleStats(data, tags, now.Unix(), r)
	}
	return stats, nil
}

func routingSampleStats(data []byte, tags string, now int64, r service.AccountRoutingRule) service.AccountRecentStats {
	var s service.AccountRecentStats
	var excluded map[uint64]bool
	if len(tags) > 0 {
		excluded = make(map[uint64]bool, len(tags)/8)
		for len(tags) >= 8 {
			excluded[binary.LittleEndian.Uint64([]byte(tags[:8]))] = true
			tags = tags[8:]
		}
	}
	cutoff := now - int64(r.WindowMinutes)*60
	full := len(data) == r.WindowRequests*sampleBytes
	for ; len(data) >= sampleBytes; data = data[sampleBytes:] {
		kind, at := data[0], int64(binary.LittleEndian.Uint64(data[1:]))
		if at <= cutoff || at > now {
			full = false
		}
		if at > now {
			continue
		}
		// An expired event can finish its cooldown, but never contributes to quality.
		if at <= cutoff && at <= now-int64(r.TrialCooldownMinutes)*60 {
			continue
		}
		// Only a partially filled window can get cold-start protection.
		if !full && r.TrialEnabled && r.MinCachePct > 0 && !s.QualifiedEarlier &&
			s.FollowupSamples >= int64(r.MinFollowupSamples) && s.Successes+s.Failures >= int64(r.MinAttempts) {
			s.QualifiedEarlier = r.Qualified(s)
		}
		if kind == 'q' {
			s.LastQueueRejectedAt = at
			if at > cutoff {
				s.QueueRejected++
			}
			continue
		}
		if kind == 's' || kind == 'w' || at-s.LastObservedAt >= 60 {
			s.ConsecutiveFailures = 0
		}
		s.LastObservedAt = at
		if kind != 's' && kind != 'w' {
			s.ConsecutiveFailures++
			if at > cutoff {
				s.Failures++
				switch kind {
				case 'r':
					s.Upstream429++
				case 'b':
					s.StreamFailures++
				case 't':
					s.Timeouts++
				}
			}
			continue
		}
		if at <= cutoff {
			continue
		}
		s.Successes++
		if ms := int64(binary.LittleEndian.Uint64(data[9:])); ms >= 0 {
			s.TTFTSumMs += ms
			s.TTFTCount++
		}
		read := int64(binary.LittleEndian.Uint64(data[17:]))
		input := int64(binary.LittleEndian.Uint64(data[25:]))
		s.RawInputTokens += input
		s.RawCacheReadTokens += read
		if excluded != nil && excluded[binary.LittleEndian.Uint64(data[33:])] {
			s.CacheFilterApplied = true
			if kind == 'w' {
				s.FilteredFollowups++
			}
			continue
		}
		s.InputTokens += input
		s.CacheReadTokens += read
		if kind == 'w' {
			s.FollowupSamples++
			s.FollowupInputTokens += input
			s.FollowupReadTokens += read
			s.LastFollowupAt = at
		}
	}
	return s
}
