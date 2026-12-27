package repository

import (
	"context"
	"encoding/json"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/cespare/xxhash/v2"
	"github.com/redis/go-redis/v9"
)

func followupBucketKey(groupID, accountID, userID int64, model string, at time.Time) string {
	return fmt.Sprintf("account:followup:%d:%d:%d:%x:%d", groupID, accountID, userID, xxhash.Sum64String(strings.TrimSpace(model)), at.Unix()/60)
}

func accountCacheFilterAdjustmentKey(groupID int64) string {
	return fmt.Sprintf("account:cache_filter:adjustment:%d", groupID)
}

func (c *gatewayCache) SetAccountCacheFilterAdjustments(ctx context.Context, groupID int64, windowMinutes int, adjustments map[int64]service.AccountCacheFilterAdjustment, ttl time.Duration) error {
	if c == nil || c.rdb == nil || groupID <= 0 || windowMinutes <= 0 {
		return nil
	}
	key := accountCacheFilterAdjustmentKey(groupID)
	if ttl <= 0 {
		ttl = 2 * time.Minute
	}
	pipe := c.rdb.Pipeline()
	// Resolve only excluded user/model minutes in the background snapshot, never on a routing read.
	var reads map[int64][]*redis.MapStringStringCmd
	for id, adjustment := range adjustments {
		for _, bucket := range adjustment.FollowupBuckets {
			if reads == nil {
				reads = make(map[int64][]*redis.MapStringStringCmd)
			}
			reads[id] = append(reads[id], pipe.HGetAll(ctx, bucket))
		}
	}
	if len(reads) > 0 {
		if _, err := pipe.Exec(ctx); err != nil {
			return err
		}
	}
	pipe.Del(ctx, key)
	values := make(map[string]any, len(adjustments)+1)
	values["__window_minutes"] = strconv.Itoa(windowMinutes)
	for accountID, adjustment := range adjustments {
		if accountID <= 0 || (adjustment.InputTokens <= 0 && adjustment.CacheReadTokens <= 0) {
			continue
		}
		for _, cmd := range reads[accountID] {
			fields := cmd.Val()
			samples, _ := strconv.ParseInt(fields["w"], 10, 64)
			input, _ := strconv.ParseInt(fields["wi"], 10, 64)
			read, _ := strconv.ParseInt(fields["wr"], 10, 64)
			adjustment.FollowupSamples += samples
			adjustment.FollowupInputTokens += input
			adjustment.FollowupReadTokens += read
		}
		raw, err := json.Marshal(adjustment)
		if err != nil {
			return err
		}
		values[strconv.FormatInt(accountID, 10)] = string(raw)
	}
	pipe.HSet(ctx, key, values)
	pipe.Expire(ctx, key, ttl)
	_, err := pipe.Exec(ctx)
	return err
}

func (c *gatewayCache) GetAccountCacheFilterAdjustments(ctx context.Context, groupID int64, windowMinutes int, accountIDs []int64) (map[int64]service.AccountCacheFilterAdjustment, error) {
	result := make(map[int64]service.AccountCacheFilterAdjustment)
	if c == nil || c.rdb == nil || groupID <= 0 || windowMinutes <= 0 || len(accountIDs) == 0 {
		return result, nil
	}
	ids := make([]int64, 0, len(accountIDs))
	fieldsToRead := make([]string, 0, len(accountIDs))
	for _, id := range accountIDs {
		if id > 0 {
			ids = append(ids, id)
			fieldsToRead = append(fieldsToRead, strconv.FormatInt(id, 10))
		}
	}
	if len(ids) == 0 {
		return result, nil
	}
	fieldsToRead = append([]string{"__window_minutes"}, fieldsToRead...)
	fields, err := c.rdb.HMGet(ctx, accountCacheFilterAdjustmentKey(groupID), fieldsToRead...).Result()
	if err != nil {
		return nil, err
	}
	if len(fields) == 0 {
		return result, nil
	}
	windowRaw, ok := fields[0].(string)
	if !ok {
		if bytes, bytesOK := fields[0].([]byte); bytesOK {
			windowRaw, ok = string(bytes), true
		}
	}
	if !ok {
		return result, nil
	}
	storedWindow, err := strconv.Atoi(windowRaw)
	if err != nil || storedWindow != windowMinutes {
		return result, nil
	}
	for i, raw := range fields[1:] {
		if raw == nil || i >= len(ids) {
			continue
		}
		var adjustment service.AccountCacheFilterAdjustment
		var encoded []byte
		switch value := raw.(type) {
		case string:
			encoded = []byte(value)
		case []byte:
			encoded = value
		default:
			continue
		}
		if json.Unmarshal(encoded, &adjustment) != nil || (adjustment.InputTokens <= 0 && adjustment.CacheReadTokens <= 0) {
			continue
		}
		result[ids[i]] = adjustment
	}
	return result, nil
}
