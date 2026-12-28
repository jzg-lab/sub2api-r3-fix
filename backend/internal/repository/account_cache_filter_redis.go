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
)

func followupBucketKey(groupID, accountID, userID int64, model string, at time.Time) string {
	identity := fmt.Sprintf("%d:%d:%d:%d:%s", groupID, accountID, userID, at.Unix()/60, strings.TrimSpace(model))
	return strconv.FormatUint(xxhash.Sum64String(identity), 16)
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
	pipe := c.rdb.TxPipeline()
	pipe.Del(ctx, key)
	values := make(map[string]any, len(adjustments)+1)
	values["__window_minutes"] = strconv.Itoa(windowMinutes)
	for accountID, adjustment := range adjustments {
		if accountID <= 0 || (adjustment.InputTokens <= 0 && adjustment.CacheReadTokens <= 0 && len(adjustment.FollowupBuckets) == 0) {
			continue
		}
		tags := make([]any, 1, len(adjustment.FollowupBuckets)+1)
		tags[0] = accountID
		for _, tag := range adjustment.FollowupBuckets {
			tags = append(tags, tag)
		}
		if len(tags) > 1 {
			filterTrialStats.Eval(ctx, pipe, []string{trialStatsKey(accountID), key}, tags...)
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
