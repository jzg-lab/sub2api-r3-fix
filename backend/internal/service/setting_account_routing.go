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
	Enabled        bool                   `json:"enabled"`
	WindowMinutes  int                    `json:"window_minutes"`
	MaxTTFTSeconds float64                `json:"max_ttft_seconds"`
	MinSuccessPct  float64                `json:"min_success_pct"`
	MinCachePct    float64                `json:"min_cache_pct"`
	MinAttempts    int                    `json:"min_attempts"`
	TrialEnabled   bool                   `json:"trial_enabled"`
	TrialPct       float64                `json:"trial_pct"`
	CacheFilter    AccountCacheFilterRule `json:"cache_filter"`
}

// AccountCacheFilterRule controls automatic exclusion of users whose cache
// rate is an outlier compared with other users on the same upstream account,
// group, and model. It only affects cache quality metrics.
type AccountCacheFilterRule struct {
	Enabled               bool    `json:"enabled"`
	WindowMinutes         int     `json:"window_minutes"`
	MinRequests           int     `json:"min_requests"`
	MinInputTokens        int64   `json:"min_input_tokens"`
	MaxUserCachePct       float64 `json:"max_user_cache_pct"`
	MinPeerMedianCachePct float64 `json:"min_peer_median_cache_pct"`
	MinPeerUsers          int     `json:"min_peer_users"`
	MinPeerGapPct         float64 `json:"min_peer_gap_pct"`
	ConsecutiveMinutes    int     `json:"consecutive_minutes"`
	ExclusionMinutes      int     `json:"exclusion_minutes"`
}

func DefaultAccountCacheFilterRule() AccountCacheFilterRule {
	return AccountCacheFilterRule{
		WindowMinutes:         10,
		MinRequests:           20,
		MinInputTokens:        50000,
		MaxUserCachePct:       20,
		MinPeerMedianCachePct: 75,
		MinPeerUsers:          3,
		MinPeerGapPct:         30,
		ConsecutiveMinutes:    3,
		ExclusionMinutes:      30,
	}
}

func (r AccountCacheFilterRule) Valid() bool {
	return r.WindowMinutes >= 2 && r.WindowMinutes <= 30 &&
		r.MinRequests >= 1 && r.MinRequests <= 100000 &&
		r.MinInputTokens >= 1 && r.MinInputTokens <= 1000000000 &&
		r.MaxUserCachePct >= 0 && r.MaxUserCachePct <= 100 &&
		r.MinPeerMedianCachePct >= 0 && r.MinPeerMedianCachePct <= 100 &&
		r.MinPeerUsers >= 1 && r.MinPeerUsers <= 1000 &&
		r.MinPeerGapPct >= 0 && r.MinPeerGapPct <= 100 &&
		r.ConsecutiveMinutes >= 1 && r.ConsecutiveMinutes <= 30 &&
		r.ExclusionMinutes >= 1 && r.ExclusionMinutes <= 1440
}

func (r AccountRoutingRule) Normalize() AccountRoutingRule {
	if r.CacheFilter == (AccountCacheFilterRule{}) {
		r.CacheFilter = DefaultAccountCacheFilterRule()
	}
	return r
}

func DefaultAccountRoutingRule() AccountRoutingRule {
	return AccountRoutingRule{WindowMinutes: 10, MaxTTFTSeconds: 5, MinSuccessPct: 90, MinCachePct: 80, MinAttempts: 10, TrialEnabled: true, TrialPct: 2, CacheFilter: DefaultAccountCacheFilterRule()}
}

func (r AccountRoutingRule) Valid() bool {
	return r.WindowMinutes >= 1 && r.WindowMinutes <= 10 &&
		r.MaxTTFTSeconds >= 0 && r.MaxTTFTSeconds <= 600 &&
		r.MinSuccessPct >= 0 && r.MinSuccessPct <= 100 && r.MinCachePct >= 0 && r.MinCachePct <= 100 &&
		r.MinAttempts >= 0 && r.MinAttempts <= 1000000 && r.TrialPct >= 0 && r.TrialPct <= 100 && r.Normalize().CacheFilter.Valid() &&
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
	rule := DefaultAccountRoutingRule()
	if json.Unmarshal([]byte(raw), &rule) != nil || !rule.Valid() {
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
