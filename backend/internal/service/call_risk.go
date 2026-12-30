package service

import (
	"cmp"
	"context"
	"crypto/sha256"
	"database/sql"
	"fmt"
	"slices"
	"time"

	infraerrors "github.com/Wei-Shaw/sub2api/internal/pkg/errors"
	"github.com/lib/pq"
)

type CallRiskFilter struct {
	GroupID    int64  `form:"group_id"`
	CampaignID int64  `form:"campaign_id"`
	Scope      string `form:"scope"`
	Queue      string `form:"queue"`
	ReviewerID int64  `form:"-"`
	ownerID    int64
}

type CallRiskSummary struct {
	AsOf          time.Time `json:"as_of"`
	Requests      int64     `json:"requests"`
	Verified      int64     `json:"verified"`
	Tokens        int64     `json:"tokens"`
	Users         int       `json:"users"`
	Sources       int       `json:"sources"`
	FlaggedUsers  int       `json:"flagged_users"`
	Clusters      int       `json:"clusters"`
	Shared        int       `json:"shared"`
	Spread        int       `json:"spread"`
	High          int       `json:"high"`
	Medium        int       `json:"medium"`
	Low           int       `json:"low"`
	ProxyRequests int64     `json:"proxy_requests"`
}

type CallRiskReport struct {
	CallRiskSummary
	Queue   *CallRiskQueue   `json:"queue,omitempty"`
	Signals []CallRiskSignal `json:"signals"`
}

type CallRiskSignal struct {
	ID            string          `json:"id,omitempty"`
	Level         string          `json:"level"`
	Review        *CallRiskReview `json:"review,omitempty"`
	RecentTokens  int64           `json:"recent_tokens"`
	Heavy         int             `json:"heavy,omitempty"`
	Rotation      int             `json:"rotation,omitempty"`
	SameModel     bool            `json:"same_model,omitempty"`
	NearLimit     int             `json:"near_limit,omitempty"`
	key           string
	ownerKey      string
	OwnerDecision string             `json:"owner_decision,omitempty"`
	KeyID         int64              `json:"key_id,omitempty"`
	KeyName       string             `json:"key_name,omitempty"`
	Overlap       int                `json:"overlap,omitempty"`
	RecentCost    float64            `json:"recent_cost,omitempty"`
	AlsoShared    bool               `json:"also_shared,omitempty"`
	Kind          string             `json:"kind"`
	CampaignID    int64              `json:"campaign_id,omitempty"`
	InviterID     int64              `json:"inviter_id,omitempty"`
	Count         int                `json:"count"`
	Requests      int64              `json:"requests"`
	Tokens        int64              `json:"tokens"`
	LastAt        time.Time          `json:"last_at"`
	Evidence      []CallRiskEvidence `json:"evidence"`
}

type CallRiskEvidence struct {
	UserID       int64   `json:"user_id"`
	Source       string  `json:"source"`
	Keys         int     `json:"keys"`
	KeyIDs       []int64 `json:"key_ids,omitempty"`
	Registration string  `json:"registration,omitempty"`
	RecentCost   float64 `json:"recent_cost,omitempty"`
	Requests     int64   `json:"requests"`
	Recent       int64   `json:"recent"`
	RecentTokens int64   `json:"recent_tokens"`
	Turn         int     `json:"turn,omitempty"`
	NearLimit    bool    `json:"near_limit,omitempty"`
	model        string
	Minutes      int                `json:"minutes"` // Bit 0 is the oldest of the last 30 minutes.
	Reward       *CallRewardBalance `json:"reward,omitempty"`
	Tokens       int64              `json:"tokens"`
	TotalTokens  int64              `json:"total_tokens"`
	FirstAt      time.Time          `json:"first_at"`
	LastAt       time.Time          `json:"last_at"`
}

type CallRewardBalance struct {
	Available int64   `json:"available"`
	Held      int64   `json:"held"`
	Frozen    int64   `json:"frozen"`
	GrantIDs  []int64 `json:"grant_ids"`
}

type callRiskRow struct {
	CallRiskEvidence
	campaign, inviter int64
	logs              int64
	keyID             int64
	keyName           string
}

// Daily review keeps key IDs while activity review combines keys by campaign.
// Unattributed usage stays in the denominator.
const callRiskQuery = `
WITH per_key AS (
 SELECT ul.user_id,ul.api_key_id,ul.call_source,ul.billing_type=$4 AS activity,
   count(*) AS logs, count(*) FILTER (WHERE tokens>0) AS requests,
   count(*) FILTER (WHERE tokens>0 AND ul.created_at >= $1::timestamptz-interval '30 minutes') AS recent,
   sum(tokens) FILTER (WHERE ul.created_at >= $1::timestamptz-interval '30 minutes') AS recent_tokens,
   sum(ul.actual_cost) FILTER (WHERE tokens>0 AND ul.created_at >= $1::timestamptz-interval '30 minutes') AS recent_cost,
   min(ul.model) FILTER (WHERE tokens>0) AS first_model, max(ul.model) FILTER (WHERE tokens>0) AS last_model,
   bit_or(1 << floor(extract(epoch FROM (ul.created_at-($1::timestamptz-interval '30 minutes')))/60)::int)
    FILTER (WHERE tokens>0 AND ul.created_at >= $1::timestamptz-interval '30 minutes') AS minutes,
   sum(tokens) AS tokens,min(ul.created_at) FILTER (WHERE tokens>0) AS first_at,
   max(ul.created_at) FILTER (WHERE tokens>0) AS last_at
 FROM usage_logs ul
 CROSS JOIN LATERAL (SELECT ul.input_tokens::bigint+ul.output_tokens+ul.cache_creation_tokens+ul.cache_read_tokens AS tokens) t
 WHERE ul.created_at >= $1::timestamptz-interval '24 hours' AND ul.created_at < $1
   AND ($6::bigint=0 OR (ul.user_id=$6 AND ul.created_at >= $1::timestamptz-interval '30 minutes'))
   AND ($2::bigint=0 OR ul.group_id=$2)
   AND ($3::text='all' OR ($3='activity' AND ul.billing_type=$4)
        OR ($3='daily' AND ul.billing_type IS DISTINCT FROM $4))
   AND ($5::bigint=0 OR ul.api_key_id IN (SELECT id FROM api_keys WHERE activity_campaign_id=$5))
 GROUP BY ul.user_id,ul.api_key_id,ul.call_source,ul.billing_type=$4
)
SELECT p.user_id,p.call_source,COALESCE(m.campaign_id,0),COALESCE(m.inviter_id,0),
 count(DISTINCT p.api_key_id) FILTER (WHERE p.requests>0),
 sum(p.logs),sum(p.requests),sum(p.recent),COALESCE(bit_or(p.minutes),0),sum(p.tokens),
 COALESCE(sum(p.recent_tokens),0),CASE WHEN min(p.first_model)=max(p.last_model) THEN min(p.first_model) ELSE '' END,
 COALESCE(min(p.first_at),$1),COALESCE(max(p.last_at),$1),
 CASE WHEN $3='daily' THEN p.api_key_id ELSE 0 END,COALESCE(max(k.name) FILTER (WHERE $3='daily'),''),COALESCE(sum(p.recent_cost),0)
FROM per_key p
LEFT JOIN api_keys k ON (p.activity OR $3='daily') AND k.id=p.api_key_id AND k.user_id=p.user_id
LEFT JOIN activity_members m ON p.activity AND k.billing_source='activity' AND m.campaign_id=k.activity_campaign_id AND m.user_id=p.user_id
WHERE ($3<>'activity' OR m.campaign_id IS NOT NULL) AND ($5=0 OR m.campaign_id=$5)
GROUP BY p.user_id,p.call_source,m.campaign_id,m.inviter_id,CASE WHEN $3='daily' THEN p.api_key_id ELSE 0 END
LIMIT 100001`

// Look for a site-wide ingress proxy even when inspecting a single campaign.
// Bound the diagnostic sample independently of the chosen filters.
const callRiskProxyQuery = `
WITH sample AS (
 SELECT user_id,call_source FROM usage_logs
 WHERE created_at >= $1::timestamptz-interval '24 hours' AND created_at < $1
 ORDER BY created_at DESC LIMIT 2000
)
SELECT call_source FROM sample WHERE call_source IS NOT NULL GROUP BY call_source
HAVING count(DISTINCT user_id)>=20 AND count(*)*10 >= (SELECT count(call_source)*9 FROM sample)
LIMIT 1`

var ErrCallRiskFilter = infraerrors.BadRequest("CALL_RISK_FILTER", "请检查调用预警的筛选条件")

func ReadCallRisk(ctx context.Context, db *sql.DB, f CallRiskFilter) (CallRiskReport, error) {
	report, err := readCallRisk(ctx, db, f)
	report.Signals = report.Signals[:min(len(report.Signals), 100)]
	return report, err
}

func readCallRisk(ctx context.Context, db *sql.DB, f CallRiskFilter) (CallRiskReport, error) {
	if f.Scope == "" {
		f.Scope = "all"
	}
	if f.GroupID < 0 || f.CampaignID < 0 || (f.Scope != "all" && f.Scope != "activity" && f.Scope != "daily") || (f.CampaignID > 0 && f.Scope != "activity") ||
		(f.Queue != "" && (f.Scope == "all" || (f.Queue != "focus" && f.Queue != "low" && f.Queue != "handled"))) {
		return CallRiskReport{}, ErrCallRiskFilter
	}
	ctx, cancel := context.WithTimeout(ctx, 12*time.Second)
	defer cancel()
	now := time.Now().UTC()
	rows, err := db.QueryContext(ctx, callRiskQuery, now, f.GroupID, f.Scope, BillingTypeActivity, f.CampaignID, f.ownerID)
	if err != nil {
		return CallRiskReport{}, err
	}
	defer func() { _ = rows.Close() }()
	var data []callRiskRow
	for rows.Next() {
		if len(data) == 100000 {
			return CallRiskReport{}, infraerrors.BadRequest("CALL_RISK_TOO_BROAD", "关联数量过多，请按分组或活动筛选")
		}
		var row callRiskRow
		var source []byte
		if err = rows.Scan(&row.UserID, &source, &row.campaign, &row.inviter, &row.Keys, &row.logs, &row.Requests, &row.Recent, &row.Minutes, &row.Tokens, &row.RecentTokens, &row.model, &row.FirstAt, &row.LastAt, &row.keyID, &row.keyName, &row.RecentCost); err != nil {
			return CallRiskReport{}, err
		}
		row.Source = string(source)
		data = append(data, row)
	}
	if err = rows.Err(); err != nil {
		return CallRiskReport{}, err
	}
	// Most users have too few origins to alert. Skip the site-wide proxy sample on their panel visits.
	if f.ownerID > 0 && len(data) < 4 {
		return CallRiskReport{}, nil
	}
	var proxy []byte
	if err := db.QueryRowContext(ctx, callRiskProxyQuery, now).Scan(&proxy); err != nil && err != sql.ErrNoRows {
		return CallRiskReport{}, err
	}
	if err := markCallRiskSpend(ctx, db, data); err != nil {
		return CallRiskReport{}, err
	}
	report := analyzeCallRisk(now, f, data, string(proxy))
	if f.Scope == "daily" && report.Spread > 0 {
		err = report.loadOwnerDecisions(ctx, db)
	}
	return report, err
}

type callAccount struct{ campaign, uid int64 }

// Load only the displayed account/campaign pairs, in one query. Monitoring and
// daily calls never need a grant list. The write rechecks the exact grants.
func ReadAdminCallRisk(ctx context.Context, db *sql.DB, f CallRiskFilter) (CallRiskReport, error) {
	if f.Scope == "" || f.Scope == "all" {
		return ReadCallRisk(ctx, db, f)
	}
	report, err := readCallRisk(ctx, db, f)
	if err == nil {
		err = report.applyCallRiskReviews(ctx, db, f)
	}
	if err != nil || f.Scope != "activity" || len(report.Signals) == 0 {
		return report, err
	}
	var campaigns, users []int64
	balances := make(map[callAccount]*CallRewardBalance)
	for _, signal := range report.Signals {
		for i := range signal.Evidence {
			row := &signal.Evidence[i]
			k := callAccount{signal.CampaignID, row.UserID}
			if balances[k] == nil {
				balances[k] = &CallRewardBalance{GrantIDs: []int64{}}
				campaigns, users = append(campaigns, k.campaign), append(users, k.uid)
			}
			row.Reward = balances[k]
		}
	}
	ctx, cancel := context.WithTimeout(ctx, 4*time.Second)
	defer cancel()
	rows, err := db.QueryContext(ctx, `SELECT g.campaign_id,g.user_id,g.id,g.state,g.tokens-g.used-g.held,g.held
 FROM unnest($1::bigint[],$2::bigint[]) AS p(campaign_id,user_id)
 JOIN activity_grants g USING(campaign_id,user_id)
 WHERE g.state IN ('active','frozen') AND g.expires_at>now() AND g.tokens>g.used
 ORDER BY g.id`, pq.Array(campaigns), pq.Array(users))
	if err != nil {
		return CallRiskReport{}, err
	}
	defer func() { _ = rows.Close() }()
	for rows.Next() {
		var k callAccount
		var id, remaining, held int64
		var state string
		if err := rows.Scan(&k.campaign, &k.uid, &id, &state, &remaining, &held); err != nil {
			return CallRiskReport{}, err
		}
		b := balances[k]
		if state == "active" {
			b.Available += remaining
			b.Held += held
			b.GrantIDs = append(b.GrantIDs, id)
		} else {
			b.Frozen += remaining
		}
	}
	return report, rows.Err()
}

type callEndpoint struct {
	campaign int64
	source   string
}
type callOrigin struct {
	callEndpoint
	uid int64
}
type callChain struct {
	callEndpoint
	inviter int64
}

func analyzeCallRisk(now time.Time, f CallRiskFilter, rows []callRiskRow, proxy string) CallRiskReport {
	out := CallRiskReport{CallRiskSummary: CallRiskSummary{AsOf: now}, Signals: []CallRiskSignal{}}
	accounts := map[int64]int64{}
	totals := map[callAccount]int64{}
	sources := map[string]bool{}
	for _, r := range rows {
		out.Requests += r.logs
		out.Tokens += r.Tokens
		accounts[r.UserID] += r.Tokens
		if r.campaign > 0 {
			totals[callAccount{r.campaign, r.UserID}] += r.Tokens
		}
		if r.Source != "" {
			out.Verified += r.logs
			if r.Source == proxy {
				out.ProxyRequests += r.logs
			} else {
				sources[r.Source] = true
			}
		}
	}
	type spreadKey struct{ campaign, uid, keyID int64 }
	spread := map[spreadKey][]CallRiskEvidence{}
	names := map[int64]string{}
	out.Users, out.Sources = len(accounts), len(sources)
	origins := map[callOrigin]CallRiskEvidence{}
	chains := map[callChain][]CallRiskEvidence{}
	for _, r := range rows {
		if !sources[r.Source] || r.Requests == 0 {
			continue
		}
		endpoint := callEndpoint{r.campaign, r.Source}
		r.TotalTokens = totals[callAccount{r.campaign, r.UserID}]
		if r.campaign > 0 && r.inviter > 0 && r.Requests >= 5 {
			if concentrated(r.CallRiskEvidence) {
				k := callChain{endpoint, r.inviter}
				chains[k] = append(chains[k], r.CallRiskEvidence)
			}
		}
		// The site view detects account switching across funding sources.
		// The rewards view keeps every campaign separate even on "all campaigns".
		if f.Scope != "activity" {
			endpoint.campaign = 0
			r.TotalTokens = accounts[r.UserID]
		}
		if f.Scope == "daily" && r.keyID > 0 && r.Recent >= 2 {
			sk := spreadKey{uid: r.UserID, keyID: r.keyID}
			r.KeyIDs = []int64{r.keyID}
			spread[sk] = append(spread[sk], r.CallRiskEvidence)
			names[r.keyID] = r.keyName
		}
		k := callOrigin{endpoint, r.UserID}
		e := origins[k]
		if e.Requests == 0 {
			e.model = r.model
		} else if e.model != r.model {
			e.model = ""
		}
		e.UserID, e.Source, e.TotalTokens = r.UserID, r.Source, r.TotalTokens
		e.Keys += r.Keys
		if f.Scope == "daily" && r.keyID > 0 {
			if r.Recent > 0 {
				e.KeyIDs = append(e.KeyIDs, r.keyID)
			}
			e.RecentCost += r.RecentCost
		}
		e.Requests += r.Requests
		e.Recent += r.Recent
		e.RecentTokens += r.RecentTokens
		e.Minutes |= r.Minutes
		e.Tokens += r.Tokens
		if e.FirstAt.IsZero() || r.FirstAt.Before(e.FirstAt) {
			e.FirstAt = r.FirstAt
		}
		if r.LastAt.After(e.LastAt) {
			e.LastAt = r.LastAt
		}
		origins[k] = e
	}
	shared := map[callEndpoint][]CallRiskEvidence{}

	for k, e := range origins {
		if e.Recent == 0 {
			continue
		}
		slices.Sort(e.KeyIDs)
		shared[k.callEndpoint] = append(shared[k.callEndpoint], e)
		if f.Scope != "daily" && e.Recent >= 2 {
			account := spreadKey{campaign: k.campaign, uid: e.UserID}
			spread[account] = append(spread[account], e)
		}
	}
	flagged := map[int64]bool{}
	add := func(kind string, campaign, inviter int64, ev []CallRiskEvidence) {
		s := CallRiskSignal{Kind: kind, CampaignID: campaign, InviterID: inviter, Count: len(ev)}
		if f.Scope == "daily" {
			s.Level = "low"
			seen := 0
			for _, e := range ev {
				s.RecentCost += e.RecentCost
				s.RecentTokens += e.RecentTokens
				s.Overlap |= seen & e.Minutes
				seen |= e.Minutes
			}
			if kind == "many_sources" {
				s.KeyID = ev[0].KeyIDs[0]
				s.KeyName = names[s.KeyID]
				s.Level = "medium"
				if s.Overlap != 0 {
					s.Level = "high"
				}
				s.ownerKey = ownerWarningKey(s.KeyID, ev)
			} else {
				s.Overlap = 0
			}
		} else {
			s.classify(ev)
		}
		switch s.Level {
		case "high":
			out.High++
		case "medium":
			out.Medium++
		default:
			out.Low++
		}
		if f.ReviewerID > 0 {
			s.identify(f, ev, now)
		}
		for i := range ev {
			e := &ev[i]
			flagged[e.UserID] = true
			s.Tokens += e.Tokens
			s.Requests += e.Requests
			if e.LastAt.After(s.LastAt) {
				s.LastAt = e.LastAt
			}
			// Labels rotate daily and cannot be matched between scopes or campaigns.
			e.Source = CallSourceLabel(now, f, campaign, e.Source)
		}
		slices.SortFunc(ev, func(a, b CallRiskEvidence) int {
			if a.Turn != b.Turn {
				if a.Turn == 0 {
					return 1
				}
				if b.Turn == 0 {
					return -1
				}
				return cmp.Compare(a.Turn, b.Turn)
			}
			return cmp.Or(b.LastAt.Compare(a.LastAt), cmp.Compare(a.UserID, b.UserID), cmp.Compare(a.Source, b.Source))
		})
		s.Evidence = ev[:min(len(ev), 50)]
		out.Signals = append(out.Signals, s)
	}
	// A site-wide set can match multiple campaigns with the very same users.
	// Finish comparing every campaign before omitting the duplicate watch.
	merged := map[callEndpoint]bool{}
	for k, ev := range chains {
		if len(ev) >= 3 {
			// Collapse identical short-window account sets into the more specific
			// alert. Keep a separate watch if other accounts share this origin.
			endpoint := k.callEndpoint
			if f.Scope != "activity" {
				endpoint.campaign = 0
			}
			alsoShared := len(shared[endpoint]) == len(ev)
			for _, e := range ev {
				if e.Recent == 0 {
					alsoShared = false
					break
				}
			}
			add("invite_cluster", k.campaign, k.inviter, ev)
			if alsoShared {
				out.Signals[len(out.Signals)-1].AlsoShared = true
				merged[endpoint] = true
			}
			out.Clusters++
		}
	}
	for k, ev := range shared {
		if !merged[k] && len(ev) >= 3 {
			add("shared_source", k.campaign, 0, ev)
			out.Shared++
		}
	}
	for k, ev := range spread {
		if len(ev) >= 4 {
			add("many_sources", k.campaign, 0, ev)
			out.Spread++
		}
	}
	out.FlaggedUsers = len(flagged)
	slices.SortFunc(out.Signals, func(a, b CallRiskSignal) int {
		if a.Level != b.Level {
			return cmp.Compare(levelOrder(a.Level), levelOrder(b.Level))
		}
		if a.Kind != b.Kind {
			if a.Kind == "invite_cluster" {
				return -1
			}
			if b.Kind == "invite_cluster" {
				return 1
			}
		}
		return cmp.Or(cmp.Compare(b.Tokens, a.Tokens), b.LastAt.Compare(a.LastAt),
			cmp.Compare(a.CampaignID, b.CampaignID), cmp.Compare(a.InviterID, b.InviterID),
			cmp.Compare(a.Evidence[0].Source, b.Evidence[0].Source), cmp.Compare(a.Evidence[0].UserID, b.Evidence[0].UserID), cmp.Compare(a.Kind, b.Kind), cmp.Compare(a.KeyID, b.KeyID))
	})
	return out
}

func CallSourceLabel(now time.Time, f CallRiskFilter, campaign int64, source string) string {
	digest := sha256.Sum256([]byte(fmt.Sprintf("%s/%s/%d/%d/%s", now.Format("2006-01-02"), f.Scope, f.GroupID, campaign, source)))
	return fmt.Sprintf("%X", digest[:5])
}
