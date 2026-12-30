package service

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"fmt"
	"slices"
	"time"

	"github.com/lib/pq"
)

// Owner acknowledgements and admin reviews share expiry cleanup, never identities.
func ownerWarningKey(keyID int64, ev []CallRiskEvidence) string {
	sources := make([]string, len(ev))
	for i, e := range ev {
		sources[i] = fmt.Sprintf("%x", e.Source)
	}
	slices.Sort(sources)
	return fmt.Sprintf("%x", sha256.Sum256([]byte(fmt.Sprintf("key-warning/%d/%d/%v", ev[0].UserID, keyID, sources))))
}

func (r *CallRiskReport) loadOwnerDecisions(ctx context.Context, db *sql.DB) error {
	var ids []int64
	var keys []string
	index := map[string]*CallRiskSignal{}
	for i := range r.Signals {
		s := &r.Signals[i]
		if s.ownerKey == "" {
			continue
		}
		ids = append(ids, s.Evidence[0].UserID)
		keys = append(keys, s.ownerKey)
		index[s.ownerKey] = s
	}
	rows, err := db.QueryContext(ctx, `SELECT signal_key,decision FROM call_risk_reviews
 JOIN unnest($1::bigint[],$2::text[]) AS requested(reviewer_id,signal_key) USING (reviewer_id,signal_key)
 WHERE expires_at>now()`, pq.Array(ids), pq.Array(keys))
	if err != nil {
		return err
	}
	defer func() { _ = rows.Close() }()
	for rows.Next() {
		var k, decision string
		if err := rows.Scan(&k, &decision); err != nil {
			return err
		}
		index[k].OwnerDecision = decision
	}
	return rows.Err()
}

type KeyWarning struct {
	ID    string `json:"id"`
	KeyID int64  `json:"key_id"`
	Name  string `json:"name"`
	Count int    `json:"count"`
}

func KeyWarnings(ctx context.Context, db *sql.DB, uid int64) ([]KeyWarning, error) {
	if uid <= 0 {
		return nil, ErrCallRiskFilter
	}
	ctx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()
	report, err := readCallRisk(ctx, db, CallRiskFilter{Scope: "daily", ownerID: uid})
	if err != nil {
		return nil, err
	}
	warnings := []KeyWarning{}
	for _, s := range report.Signals {
		if s.ownerKey != "" && s.OwnerDecision == "" {
			warnings = append(warnings, KeyWarning{s.ownerKey, s.KeyID, s.KeyName, s.Count})
		}
	}
	return warnings, nil
}

func AcknowledgeKeyWarning(ctx context.Context, db *sql.DB, uid int64, d CallRiskDecision) error {
	if len(d.ID) != 64 || (d.Action != "normal" && d.Action != "snooze") {
		return ErrCallRiskFilter
	}
	warnings, err := KeyWarnings(ctx, db, uid)
	if err != nil {
		return err
	}
	if !slices.ContainsFunc(warnings, func(w KeyWarning) bool { return w.ID == d.ID }) {
		return ErrCallRiskChanged
	}
	hours := 24
	if d.Action == "normal" {
		hours = 24 * 30
	}
	return saveCallRiskReview(ctx, db, uid, d.ID, d.Action, hours)
}
