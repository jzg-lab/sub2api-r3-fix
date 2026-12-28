package service

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"sync"
	"time"
)

// Zero disables an individual quality gate. Trial traffic has a separate switch
// and only applies while this group's custom routing is enabled.
type AccountRoutingRule struct {
	Enabled              bool                   `json:"enabled"`
	WindowRequests       int                    `json:"window_requests"`
	WindowMinutes        int                    `json:"window_minutes"`
	MaxTTFTSeconds       float64                `json:"max_ttft_seconds"`
	MinSuccessPct        float64                `json:"min_success_pct"`
	MinCachePct          float64                `json:"min_cache_pct"`
	MinAttempts          int                    `json:"min_attempts"`
	TrialEnabled         bool                   `json:"trial_enabled"`
	TrialPct             float64                `json:"trial_pct"`
	MinFollowupSamples   int                    `json:"min_followup_samples"`
	TrialCooldownMinutes int                    `json:"trial_cooldown_minutes"`
	CacheFilter          AccountCacheFilterRule `json:"cache_filter"`
}

// AccountCacheFilterRule controls automatic exclusion of users whose cache
// rate is an outlier compared with other users on the same upstream account,
// group, and model. It only affects cache quality metrics.
type AccountCacheFilterRule struct {
	Enabled    bool   `json:"enabled"`
	WindowMode string `json:"window_mode"`
	WindowSize int    `json:"window_size"`
}

const (
	DefaultRoutingRequests = 100
	MaxRoutingRequests     = 1000
	DefaultRoutingMinutes  = 360
	MaxRoutingMinutes      = 1440
	CacheFilterMinutes     = "minutes"
	CacheFilterRequests    = "requests"
)

// Rules saved before rolling windows had only an enable flag.
func (r AccountRoutingRule) Normalize() AccountRoutingRule {
	if r.CacheFilter.WindowMode == "" && r.CacheFilter.WindowSize == 0 {
		r.CacheFilter.WindowMode = CacheFilterMinutes
		r.CacheFilter.WindowSize = 30
	}
	return r
}

func (r AccountCacheFilterRule) valid() bool {
	switch r.WindowMode {
	case CacheFilterMinutes:
		return r.WindowSize >= 1 && r.WindowSize <= 1440
	case CacheFilterRequests:
		// All users, including the three peers, need a full sample.
		return r.WindowSize >= (cacheFilterMinPeers+1)*cacheFilterMinRequests && r.WindowSize <= 100000
	}
	return false
}

// Initialize only the fields omitted by older clients. A missing window is still invalid.
func AccountRoutingRuleForDecode() AccountRoutingRule {
	return AccountRoutingRule{MinFollowupSamples: 10, TrialCooldownMinutes: 10}
}

func DefaultAccountRoutingRule() AccountRoutingRule {
	r := AccountRoutingRuleForDecode()
	r.WindowRequests = DefaultRoutingRequests
	r.WindowMinutes, r.MaxTTFTSeconds, r.MinSuccessPct, r.MinCachePct = DefaultRoutingMinutes, 5, 90, 80
	r.MinAttempts, r.TrialPct = 20, 5
	return r.Normalize()
}

func (r AccountRoutingRule) Valid() bool {
	return r.valid(MaxRoutingRequests)
}

func (r AccountRoutingRule) valid(maxRequests int) bool {
	return r.Normalize().CacheFilter.valid() && r.WindowMinutes >= 1 && r.WindowMinutes <= MaxRoutingMinutes &&
		r.WindowRequests >= 1 && r.WindowRequests <= maxRequests && r.MinAttempts <= r.WindowRequests &&
		(!r.TrialEnabled || r.MinCachePct == 0 || r.MinFollowupSamples <= r.WindowRequests) &&
		r.MaxTTFTSeconds >= 0 && r.MaxTTFTSeconds <= 600 &&
		r.MinSuccessPct >= 0 && r.MinSuccessPct <= 100 && r.MinCachePct >= 0 && r.MinCachePct <= 100 &&
		r.MinAttempts >= 0 && r.TrialPct >= 0 && r.TrialPct <= 100 &&
		r.MinFollowupSamples >= 1 && r.MinFollowupSamples <= 1000000 &&
		r.TrialCooldownMinutes >= 1 && r.TrialCooldownMinutes <= 10 &&
		(!r.TrialEnabled || (r.MinAttempts > 0 && r.TrialPct > 0))
}

func accountRoutingKey(id int64) string {
	return fmt.Sprintf("account_routing_rule_%d", id)
}

// A write replaces one group only. Serialize cache refreshes with saves for
// that group so a slow pre-save read cannot republish the old rule.
type accountRoutingCacheEntry struct {
	mu      sync.Mutex
	rule    AccountRoutingRule
	expires time.Time
}

func (s *SettingService) accountRoutingEntry(id int64) *accountRoutingCacheEntry {
	s.accountRoutingMu.Lock()
	defer s.accountRoutingMu.Unlock()
	if entry := s.accountRoutingCache[id]; entry != nil {
		return entry
	}
	if s.accountRoutingCache == nil {
		s.accountRoutingCache = make(map[int64]*accountRoutingCacheEntry)
	}
	entry := &accountRoutingCacheEntry{}
	s.accountRoutingCache[id] = entry
	return entry
}

func (s *SettingService) GetAccountRoutingRule(ctx context.Context, id int64) (AccountRoutingRule, error) {
	raw, err := s.settingRepo.GetValue(ctx, accountRoutingKey(id))
	if errors.Is(err, ErrSettingNotFound) {
		return DefaultAccountRoutingRule(), nil
	}
	if err != nil {
		return AccountRoutingRule{}, err
	}
	return DecodeAccountRoutingRule(raw)
}

// Old clients and stored rules used minutes for short-term health only.
// Preserve their minimums without making that short window the new age limit.
func (r *AccountRoutingRule) UnmarshalJSON(data []byte) error {
	type plain AccountRoutingRule
	input := struct {
		*plain
		Count json.RawMessage `json:"window_requests"`
	}{plain: (*plain)(r)}
	if err := json.Unmarshal(data, &input); err != nil {
		return err
	}
	if input.Count != nil {
		r.WindowRequests = 0
		return json.Unmarshal(input.Count, &r.WindowRequests)
	}
	r.WindowRequests = max(DefaultRoutingRequests, max(r.MinAttempts, r.MinFollowupSamples))
	if r.WindowMinutes > 0 && r.WindowMinutes <= 10 {
		r.WindowMinutes = DefaultRoutingMinutes
	}
	return nil
}

func DecodeAccountRoutingRule(raw string) (AccountRoutingRule, error) {
	rule := DefaultAccountRoutingRule()
	rule.MinAttempts, rule.TrialEnabled, rule.TrialPct = 10, true, 2
	// A preexisting minimum may exceed the limit on new windows.
	if err := json.Unmarshal([]byte(raw), &rule); err != nil || !rule.valid(1000000) {
		return AccountRoutingRule{}, errors.New("invalid account routing rule")
	}
	return rule, nil
}

func (s *SettingService) SetAccountRoutingRule(ctx context.Context, id int64, rule AccountRoutingRule) error {
	rule = rule.Normalize()
	if id <= 0 || !rule.Valid() {
		return errors.New("invalid account routing rule")
	}
	raw, err := json.Marshal(rule)
	if err != nil {
		return err
	}
	entry := s.accountRoutingEntry(id)
	entry.mu.Lock()
	defer entry.mu.Unlock()
	if err := s.settingRepo.Set(ctx, accountRoutingKey(id), string(raw)); err != nil {
		return err
	}
	entry.rule, entry.expires = rule, time.Now().Add(15*time.Second)
	return nil
}

func (s *SettingService) accountRoutingRule(ctx context.Context, groupID *int64) AccountRoutingRule {
	if s == nil || s.settingRepo == nil || groupID == nil || *groupID <= 0 {
		return AccountRoutingRule{}
	}
	entry := s.accountRoutingEntry(*groupID)
	entry.mu.Lock()
	defer entry.mu.Unlock()
	if time.Now().After(entry.expires) {
		dbCtx, cancel := context.WithTimeout(ctx, 50*time.Millisecond)
		defer cancel()
		rule, err := s.GetAccountRoutingRule(dbCtx, *groupID)
		if err != nil {
			entry.rule, entry.expires = AccountRoutingRule{}, time.Now().Add(time.Second)
		} else {
			entry.rule, entry.expires = rule, time.Now().Add(15*time.Second)
		}
	}
	return entry.rule
}
