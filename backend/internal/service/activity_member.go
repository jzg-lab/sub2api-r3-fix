package service

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"errors"
	"fmt"
	"net/netip"
	"strings"
	"time"

	infraerrors "github.com/Wei-Shaw/sub2api/internal/pkg/errors"
)

var (
	ErrActivityUnavailable = infraerrors.Conflict("ACTIVITY_UNAVAILABLE", "活动未开放或已暂停")
	ErrActivityEmpty       = infraerrors.Conflict("ACTIVITY_EMPTY", "本次奖励的可用奖池不足")
	ErrActivityDailyLimit  = infraerrors.Conflict("ACTIVITY_DAILY_LIMIT", "今日新增奖励额度不足，活动期间可于北京时间次日零点后重试")
	ErrActivityReview      = infraerrors.Conflict("ACTIVITY_REVIEW", "该记录的状态已改变，请刷新后复核")
	ErrActivityAttribution = infraerrors.Conflict("ACTIVITY_ATTRIBUTION", "尚未确认本次邀请关系")
)

type ActivityClient struct {
	IP     string
	Device string
}

type ActivitySignup struct {
	CampaignID int64
	Code       string
	Client     ActivityClient
}

type activityEvidence struct{ ip, device, email string }

func (s *ActivityService) evidence(id int64, client ActivityClient, email string) activityEvidence {
	var evidence activityEvidence
	if s.cfg == nil || s.cfg.JWT.Secret == "" {
		return evidence
	}
	tag := func(kind, value string) string {
		h := hmac.New(sha256.New, []byte(s.cfg.JWT.Secret))
		_, _ = fmt.Fprintf(h, "activity/v1/%d/%s/%s", id, kind, value)
		return hex.EncodeToString(h.Sum(nil))
	}
	if addr, err := netip.ParseAddr(client.IP); err == nil && !addr.IsUnspecified() {
		addr = addr.Unmap()
		if addr.Is6() {
			addr = netip.PrefixFrom(addr.WithZone(""), 64).Masked().Addr()
		}
		evidence.ip = tag("network", addr.String())
	}
	if client.Device != "" {
		evidence.device = tag("device", client.Device)
	}
	if email != "" {
		evidence.email = tag("inbox", NormalizeEmailForAliasDedup(email))
	}
	return evidence
}

func (s *ActivityService) Public(ctx context.Context, id int64) (Activity, error) {
	if !s.Enabled() || id <= 0 {
		return Activity{}, ErrActivityMissing
	}
	a, err := readActivity(s.db.QueryRowContext(ctx, activitySelect+` WHERE c.id=$1 AND c.state<>'draft' AND NOT c.hidden`, id), time.Now())
	a.forViewer(0)
	return a, err
}

// The campaign row serializes eligibility decisions, changes to the available
// pool, tier assignment and administrative overrides across all instances.
type activityTx struct {
	*sql.Tx
	Activity
	now time.Time
}

func (s *ActivityService) withCampaign(ctx context.Context, id int64, fn func(*activityTx) error) error {
	if !s.Enabled() || id <= 0 {
		return ErrActivityForbidden
	}
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()
	a, err := readActivity(tx.QueryRowContext(ctx, activitySelect+` WHERE c.id=$1 AND c.state<>'draft' FOR UPDATE OF c`, id), time.Now())
	if err != nil {
		return err
	}
	now := time.Now().UTC().Truncate(time.Microsecond)
	a.Phase = a.phaseAt(now)
	if err = fn(&activityTx{tx, a, now}); err != nil {
		return err
	}
	return tx.Commit()
}

func (tx *activityTx) open() error {
	// Only new joins and signup attribution use open. Existing claims and
	// granted keys keep their own deadlines even when the campaign is hidden.
	if tx.Hidden {
		return ErrActivityMissing
	}
	if tx.Phase == "exhausted" {
		return ErrActivityEmpty
	}
	if tx.Phase != "active" {
		return ErrActivityUnavailable
	}
	return nil
}

// RecordSignup is called only by the successful email signup path. An existing
// session cannot attach itself to a campaign by supplying a referral later.
func (s *ActivityService) RecordSignup(ctx context.Context, signup ActivitySignup, uid int64, emailVerified bool) error {
	code := strings.ToUpper(strings.TrimSpace(signup.Code))
	if !emailVerified || uid <= 0 || len(code) != 12 {
		return ErrActivityAttribution
	}
	return s.withCampaign(ctx, signup.CampaignID, func(tx *activityTx) error {
		if err := tx.open(); err != nil {
			return err
		}
		var inviter int64
		var email string
		var invIP, invDevice string
		err := tx.QueryRowContext(ctx, `SELECT u.email,m.user_id,m.ip_tag,m.device_tag
    FROM users u JOIN activity_members m ON m.campaign_id=$1 AND m.invite_code=$3
    JOIN users owner ON owner.id=m.user_id AND owner.deleted_at IS NULL AND owner.status='active'
    WHERE u.id=$2 AND u.id<>m.user_id AND u.status='active' AND u.deleted_at IS NULL
    AND u.created_at >= $4 AND u.created_at < $5 AND u.created_at >= m.joined_at`,
			tx.ID, uid, code, tx.StartsAt, tx.EndsAt).Scan(&email, &inviter, &invIP, &invDevice)
		if errors.Is(err, sql.ErrNoRows) {
			return ErrActivityAttribution
		}
		if err != nil {
			return err
		}
		local, domain, ok := strings.Cut(strings.TrimSpace(email), "@")
		if !ok || local == "" || !strings.EqualFold(domain, "qq.com") {
			return ErrActivityAttribution
		}
		ev := s.evidence(tx.ID, signup.Client, email)
		if ev.email == "" {
			return ErrActivityAttribution
		}
		var repeatedIP, repeatedDevice bool
		err = tx.QueryRowContext(ctx, `SELECT
    EXISTS(SELECT 1 FROM activity_members WHERE campaign_id=$1 AND inviter_id IS NOT NULL AND ip_tag=$2 AND user_id<>$4),
    EXISTS(SELECT 1 FROM activity_members WHERE campaign_id=$1 AND inviter_id IS NOT NULL AND device_tag=$3 AND user_id<>$4)`,
			tx.ID, ev.ip, ev.device, uid).Scan(&repeatedIP, &repeatedDevice)
		if err != nil {
			return err
		}
		var risk string
		switch {
		case ev.ip == "" || ev.device == "":
			risk = "missing_evidence"
		case ev.device == invDevice:
			risk = "inviter_device"
		case ev.ip == invIP:
			risk = "inviter_network"
		case repeatedDevice:
			risk = "duplicate_device"
		case repeatedIP:
			risk = "duplicate_network"
		}
		_, err = tx.ExecContext(ctx, `INSERT INTO activity_members(campaign_id,user_id,inviter_id,state,risk,ip_tag,device_tag,email_tag)
    VALUES($1,$2,$3,'pending',$4,$5,$6,$7) ON CONFLICT (campaign_id,user_id) DO NOTHING`, tx.ID, uid, inviter, risk, ev.ip, ev.device, ev.email)
		return err
	})
}

// Sharing is open even when the member still needs to unlock their rewards.
func (s *ActivityService) Join(ctx context.Context, id, uid int64, client ActivityClient) error {
	return s.withCampaign(ctx, id, func(tx *activityTx) error {
		tx.forViewer(uid)
		if err := tx.open(); err != nil {
			return err
		}
		ev := s.evidence(id, client, "")
		var paid bool
		err := tx.QueryRowContext(ctx, `SELECT u.created_at<$2 AND COALESCE(a.total,0)>0
    FROM users u LEFT JOIN membership_accounts a ON a.user_id=u.id
    WHERE u.id=$1 AND u.status='active' AND u.deleted_at IS NULL`, uid, tx.StartsAt).Scan(&paid)
		if errors.Is(err, sql.ErrNoRows) {
			return ErrActivityForbidden
		}
		if err != nil {
			return err
		}
		if tx.ClaimAliyun || ev.ip == "" || ev.device == "" {
			paid = false
		}
		_, err = tx.ExecContext(ctx, `INSERT INTO activity_members(campaign_id,user_id,ip_tag,device_tag,state,method,verified_at)
    VALUES($1,$2,$3,$4,CASE WHEN $5 THEN 'approved' ELSE 'pending' END,
    CASE WHEN $5 THEN 'paid' ELSE '' END,CASE WHEN $5 THEN now() END)
    ON CONFLICT (campaign_id,user_id) DO NOTHING`, id, uid, ev.ip, ev.device, paid)
		return err
	})
}

type activityMember struct {
	uid, inviter            int64
	applied                 bool
	state, risk, ip, device string
}

func (tx *activityTx) member(ctx context.Context, uid int64, allowInactive bool) (activityMember, error) {
	m := activityMember{uid: uid}
	err := tx.QueryRowContext(ctx, `SELECT COALESCE(m.inviter_id,0),m.state,m.risk,m.ip_tag,m.device_tag,m.newcomer_applied
 FROM activity_members m JOIN users u ON u.id=m.user_id
 WHERE m.campaign_id=$1 AND m.user_id=$2 AND ($3 OR (u.deleted_at IS NULL AND u.status='active'))
 FOR UPDATE OF m`, tx.ID, uid, allowInactive).Scan(&m.inviter, &m.state, &m.risk, &m.ip, &m.device, &m.applied)
	if errors.Is(err, sql.ErrNoRows) {
		return m, ErrActivityMissing
	}
	return m, err
}

// Challenge verification happens before taking any database locks. An absent
// provider is a manual-review result, never a successful captcha.
func (s *ActivityService) Unlock(ctx context.Context, id, uid int64, client ActivityClient, passed bool) error {
	return s.withCampaign(ctx, id, func(tx *activityTx) error {
		m, err := tx.member(ctx, uid, false)
		if err != nil {
			return err
		}
		if m.state == "approved" || m.state == "review" {
			return nil
		}
		if tx.ClaimAliyun && !passed {
			return ErrAliyunCaptchaVerificationFailed
		}
		if m.state != "pending" {
			return ErrActivityReview
		}
		tx.forViewer(uid)
		if (tx.now.Before(tx.StartsAt) && !tx.EarlyAccess) || (tx.now.Before(tx.EndsAt) && tx.State != "published") {
			return ErrActivityUnavailable
		}
		if !tx.now.Before(tx.EndsAt) {
			var waiting bool
			err = tx.QueryRowContext(ctx, `SELECT EXISTS(SELECT 1 FROM activity_grants WHERE campaign_id=$1 AND user_id=$2 AND state='waiting')
    OR EXISTS(SELECT 1 FROM activity_members WHERE campaign_id=$1 AND inviter_id=$2 AND state='review' AND newcomer_applied)`, id, uid).Scan(&waiting)
			if err != nil {
				return err
			}
			if !waiting || !tx.now.Before(tx.EndsAt.Add(activityClaimGrace)) {
				return ErrActivityUnavailable
			}
		}
		ev := s.evidence(id, client, "")
		if m.risk == "" {
			switch {
			case ev.ip == "" || m.ip == "" || m.device == "" || ev.device == "":
				m.risk = "missing_evidence"
			case m.device != ev.device:
				m.risk = "device_changed"
			case !passed:
				m.risk = "manual"
			}
		}
		if m.inviter != 0 && tx.now.Before(tx.EndsAt) {
			if err = tx.reserve(ctx, m.inviter, 1); err != nil {
				return err
			}
			m.applied = true
		}
		if m.risk != "" {
			_, err = tx.ExecContext(ctx, `UPDATE activity_members SET state='review',risk=$3,newcomer_applied=$4,applied_at=$5 WHERE campaign_id=$1 AND user_id=$2`, id, uid, m.risk, m.applied, tx.now)
			return err
		}
		return tx.approve(ctx, m, "captcha")
	})
}
