package service

import (
	"cmp"
	"context"
	"database/sql"
	"slices"
	"time"

	"github.com/lib/pq"
)

const heavyOriginTokens = 500_000

func concentrated(e CallRiskEvidence) bool {
	return e.TotalTokens > 0 && e.Tokens >= e.TotalTokens-e.TotalTokens/5
}

func levelOrder(level string) int {
	switch level {
	case "high":
		return 0
	case "medium":
		return 1
	default:
		return 2
	}
}

// A frozen, expired or reserved grant can have no available balance without
// having been spent. Use the actual ledger, only for potential referral chains.
func markCallRiskSpend(ctx context.Context, db *sql.DB, data []callRiskRow) error {
	near := map[callAccount]bool{}
	var campaigns, users []int64
	for _, r := range data {
		if r.campaign == 0 || r.inviter == 0 || r.Source == "" || r.Requests < 5 || r.Tokens < heavyOriginTokens {
			continue
		}
		k := callAccount{r.campaign, r.UserID}
		if _, seen := near[k]; seen {
			continue
		}
		near[k] = false
		campaigns = append(campaigns, k.campaign)
		users = append(users, k.uid)
	}
	if len(users) < 2 {
		return nil
	}
	rows, err := db.QueryContext(ctx, `SELECT campaign_id,user_id FROM activity_grants
 WHERE granted_at<=now() AND (campaign_id,user_id) IN (SELECT * FROM unnest($1::bigint[],$2::bigint[]))
 GROUP BY campaign_id,user_id HAVING sum(used)*10>=sum(tokens)*9`, pq.Array(campaigns), pq.Array(users))
	if err != nil {
		return err
	}
	defer func() { _ = rows.Close() }()
	for rows.Next() {
		var k callAccount
		if err := rows.Scan(&k.campaign, &k.uid); err != nil {
			return err
		}
		near[k] = true
	}
	if err := rows.Err(); err != nil {
		return err
	}
	for i, r := range data {
		data[i].NearLimit = near[callAccount{r.campaign, r.UserID}]
	}
	return nil
}

// Network evidence alone is low. Evaluate the entire group before trimming
// details for display. Only the referral rule can use the full 24-hour volume.
func (s *CallRiskSignal) classify(ev []CallRiskEvidence) {
	s.Level = "low"
	var recent int64
	var heavy []*CallRiskEvidence
	for i := range ev {
		e := &ev[i]
		recent += e.Recent
		s.RecentTokens += e.RecentTokens
		if s.Kind == "many_sources" || !concentrated(*e) {
			continue
		}
		calls, amount := e.Recent, e.RecentTokens
		if s.Kind == "invite_cluster" {
			calls, amount = e.Requests, e.Tokens
		}
		if calls >= 5 && amount >= heavyOriginTokens {
			heavy = append(heavy, e)
		}
	}
	if s.Kind == "many_sources" {
		if recent >= 20 && s.RecentTokens >= 2_000_000 {
			s.Level = "medium"
		}
		return
	}
	s.Heavy = len(heavy)
	if s.Kind == "invite_cluster" || len(heavy) >= 3 {
		s.Level = "medium"
	}
	if len(heavy) < 3 {
		return
	}
	// Compare actual first/last calls, never the display's one-minute buckets.
	// Overlap, simultaneous calls and a long break all end a possible sequence.
	slices.SortFunc(heavy, func(a, b *CallRiskEvidence) int {
		return cmp.Or(a.FirstAt.Compare(b.FirstAt), a.LastAt.Compare(b.LastAt), cmp.Compare(a.UserID, b.UserID))
	})
	var best []*CallRiskEvidence
	// Prefer a corroborated sub-sequence. One more caller with a different
	// model must not downgrade an already established chain.
	bestHigh := false
	consider := func(run []*CallRiskEvidence, high bool) {
		if len(run) >= 3 && ((high && !bestHigh) || (high == bestHigh && len(run) > len(best))) {
			best, bestHigh = run, high
		}
	}
	start, same, spent := 0, 0, 0
	for i, e := range heavy {
		if !e.LastAt.After(e.FirstAt) {
			start, same, spent = i+1, i+1, 0
			continue
		}
		if i > start {
			gap := e.FirstAt.Sub(heavy[i-1].LastAt)
			if gap <= 0 || gap > 5*time.Minute {
				start, same, spent = i, i, 0
			} else if heavy[i-1].model != e.model {
				same = i
			}
		}
		if e.NearLimit {
			spent++
		}
		consider(heavy[start:i+1], spent >= 2)
		if e.model != "" {
			consider(heavy[same:i+1], true)
		}
	}
	if len(best) < 3 {
		return
	}
	s.Rotation = len(best)
	s.SameModel = best[0].model != ""
	for i, e := range best {
		e.Turn = i + 1
		if e.model != best[0].model {
			s.SameModel = false
		}
		if e.NearLimit {
			s.NearLimit++
		}
	}
	if bestHigh {
		s.Level = "high"
	}
}
