package repository

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/service"
)

// Store only public usage fields. Never serialize the full log (account, routing, IP, headers).
type enterpriseReceipt struct {
	Key    int64            `json:"api_key_id"`
	Group  int64            `json:"group_id"`
	Model  string           `json:"model"`
	Cost   float64          `json:"cost"`
	Detail enterpriseDetail `json:"detail"`
}

type enterpriseDetail struct {
	*service.EnterpriseRefs
	RequestID              string    `json:"request_id"`
	SessionID              *string   `json:"session_id,omitempty"`
	RequestedAt            time.Time `json:"requested_at"`
	RequestType            string    `json:"request_type"`
	BillingMode            *string   `json:"billing_mode,omitempty"`
	ServiceTier            *string   `json:"service_tier,omitempty"`
	LongContext            bool      `json:"long_context,omitempty"`
	InputTokens            int       `json:"input_tokens"`
	OutputTokens           int       `json:"output_tokens"`
	ReasoningTokens        int       `json:"reasoning_tokens"`
	CacheCreationTokens    int       `json:"cache_creation_tokens"`
	CacheReadTokens        int       `json:"cache_read_tokens"`
	CacheCreation5mTokens  int       `json:"cache_creation_5m_tokens,omitempty"`
	CacheCreation1hTokens  int       `json:"cache_creation_1h_tokens,omitempty"`
	CacheCreation30mTokens int       `json:"cache_creation_30m_tokens,omitempty"`
	CacheCreation12hTokens int       `json:"cache_creation_12h_tokens,omitempty"`
	InputCost              float64   `json:"input_cost"`
	OutputCost             float64   `json:"output_cost"`
	CacheCreationCost      float64   `json:"cache_creation_cost"`
	CacheReadCost          float64   `json:"cache_read_cost"`
	TotalCost              float64   `json:"total_cost"`
	RateMultiplier         float64   `json:"rate_multiplier"`
	DurationMs             *int      `json:"duration_ms,omitempty"`
	FirstTokenMs           *int      `json:"first_token_ms,omitempty"`
	ImageCount             int       `json:"image_count,omitempty"`
	ImageSize              *string   `json:"image_size,omitempty"`
	ImageInputTokens       int       `json:"image_input_tokens,omitempty"`
	ImageOutputTokens      int       `json:"image_output_tokens,omitempty"`
	ImageInputCost         float64   `json:"image_input_cost,omitempty"`
	ImageOutputCost        float64   `json:"image_output_cost,omitempty"`
	VideoCount             int       `json:"video_count,omitempty"`
	VideoResolution        *string   `json:"video_resolution,omitempty"`
	VideoDurationSeconds   *int      `json:"video_duration_seconds,omitempty"`
}

func writeEnterpriseUsage(ctx context.Context, tx *sql.Tx, uid int64, cmds []*service.UsageBillingCommand, applied []bool) error {
	var receipts []enterpriseReceipt
	for i, cmd := range cmds {
		u := cmd.EnterpriseUsage
		if u == nil || (applied != nil && !applied[i]) {
			continue
		}
		if u.GroupID == nil || *u.GroupID <= 0 || cmd.UserID != uid || cmd.TeamCost != 0 || cmd.SubscriptionCost != 0 {
			return errors.New("invalid enterprise charge")
		}
		model := u.RequestedModel
		if model == "" {
			model = u.Model
		}
		if receipts == nil {
			receipts = make([]enterpriseReceipt, 0, len(cmds))
		}
		receipts = append(receipts, enterpriseReceipt{cmd.APIKeyID, *u.GroupID, model, cmd.BalanceCost, enterpriseDetail{
			EnterpriseRefs:         u.EnterpriseRefs,
			RequestID:              cmd.RequestID,
			SessionID:              u.SessionID,
			RequestedAt:            u.CreatedAt,
			RequestType:            u.EffectiveRequestType().String(),
			BillingMode:            u.BillingMode,
			ServiceTier:            u.ServiceTier,
			LongContext:            u.LongContextBillingApplied,
			InputTokens:            u.InputTokens,
			OutputTokens:           u.OutputTokens,
			ReasoningTokens:        u.ReasoningTokens,
			CacheCreationTokens:    u.CacheCreationTokens,
			CacheReadTokens:        u.CacheReadTokens,
			CacheCreation5mTokens:  u.CacheCreation5mTokens,
			CacheCreation1hTokens:  u.CacheCreation1hTokens,
			CacheCreation30mTokens: u.CacheCreation30mTokens,
			CacheCreation12hTokens: u.CacheCreation12hTokens,
			InputCost:              u.InputCost,
			OutputCost:             u.OutputCost,
			CacheCreationCost:      u.CacheCreationCost,
			CacheReadCost:          u.CacheReadCost,
			TotalCost:              u.TotalCost,
			RateMultiplier:         u.RateMultiplier,
			DurationMs:             u.DurationMs,
			FirstTokenMs:           u.FirstTokenMs,
			ImageCount:             u.ImageCount,
			ImageSize:              u.ImageSize,
			ImageInputTokens:       u.ImageInputTokens,
			ImageOutputTokens:      u.ImageOutputTokens,
			ImageInputCost:         u.ImageInputCost,
			ImageOutputCost:        u.ImageOutputCost,
			VideoCount:             u.VideoCount,
			VideoResolution:        u.VideoResolution,
			VideoDurationSeconds:   u.VideoDurationSeconds,
		}})
	}
	if len(receipts) == 0 {
		return nil
	}
	return insertEnterpriseReceipts(ctx, tx, uid, receipts)
}

func insertEnterpriseReceipts(ctx context.Context, tx *sql.Tx, uid int64, receipts []enterpriseReceipt) error {
	raw, err := json.Marshal(receipts)
	if err != nil {
		return err
	}
	// Serialize even zero-cost requests before allocating cursor IDs, so polling cannot miss a late commit.
	_, err = tx.ExecContext(ctx, `WITH locked AS MATERIALIZED (SELECT id FROM users WHERE id=$1 FOR NO KEY UPDATE)
 INSERT INTO enterprise_usage(user_id,api_key_id,group_id,model,cost,detail)
 SELECT locked.id,r.api_key_id,r.group_id,r.model,r.cost,r.detail FROM locked CROSS JOIN
 jsonb_to_recordset($2::jsonb) AS r(api_key_id bigint,group_id bigint,model text,cost numeric,detail jsonb)`, uid, string(raw))
	return err
}
