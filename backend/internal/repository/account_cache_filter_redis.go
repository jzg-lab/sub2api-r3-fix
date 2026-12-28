package repository

import (
	"context"
	"encoding/binary"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/cespare/xxhash/v2"
)

func cacheSampleTag(groupID, accountID, userID int64, model string, at time.Time) uint64 {
	identity := fmt.Sprintf("%d:%d:%d:%d:%s", groupID, accountID, userID, at.Unix()/60, strings.TrimSpace(model))
	return xxhash.Sum64String(identity)
}

func accountCacheFilterAdjustmentKey(groupID int64) string {
	return fmt.Sprintf("account:cache_filter:samples:%d", groupID)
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
	for accountID, tags := range adjustments {
		if accountID <= 0 || len(tags) == 0 {
			continue
		}
		data := make([]byte, 0, 8*len(tags))
		for _, tag := range tags {
			data = binary.LittleEndian.AppendUint64(data, tag)
		}
		values[strconv.FormatInt(accountID, 10)] = data
	}
	pipe.HSet(ctx, key, values)
	pipe.Expire(ctx, key, ttl)
	_, err := pipe.Exec(ctx)
	return err
}
