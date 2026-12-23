//go:build integration

package repository

import (
	"encoding/json"
	"net/http/httptest"
	"sync"
	"testing"

	"github.com/Wei-Shaw/sub2api/internal/config"
	"github.com/Wei-Shaw/sub2api/internal/server/middleware"
	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/shopspring/decimal"
	"github.com/stretchr/testify/require"
)

// Team operations commit across connections. Remove only this fixture's rows,
// including soft-deleted memberships that still reference their users.
func cleanupTeamFixture(t *testing.T, teamID int64, userIDs ...int64) {
	t.Helper()
	for _, query := range []string{
		`DELETE FROM team_requests WHERE team_id=$1`,
		`DELETE FROM team_invitations WHERE team_id=$1`,
		`DELETE FROM team_wallet_ledger WHERE team_id=$1`,
		`DELETE FROM usage_billing_dedup WHERE api_key_id IN
			(SELECT k.id FROM api_keys k JOIN team_members m ON m.id=k.team_member_id WHERE m.team_id=$1)`,
		`DELETE FROM api_keys WHERE team_member_id IN (SELECT id FROM team_members WHERE team_id=$1)`,
		`DELETE FROM team_members WHERE team_id=$1`,
		`DELETE FROM teams WHERE id=$1`,
	} {
		_, err := integrationDB.Exec(query, teamID)
		require.NoError(t, err, "clean up team fixture")
	}
	for _, uid := range userIDs {
		_, err := integrationDB.Exec("DELETE FROM batch_image_jobs WHERE user_id=$1", uid)
		require.NoError(t, err)
		_, err = integrationDB.Exec("DELETE FROM users WHERE id=$1", uid)
		require.NoError(t, err)
	}
}

func TestTeamCollaboration(t *testing.T) {
	ctx := t.Context()
	c, db := testEntClient(t), integrationDB
	owner := mustCreateUser(t, c, &service.User{Balance: 100})
	member := mustCreateUser(t, c, &service.User{})
	other := mustCreateUser(t, c, &service.User{})
	group := mustCreateGroup(t, c, &service.Group{Name: uuid.NewString(), RateMultiplier: 1})
	private := mustCreateGroup(t, c, &service.Group{Name: uuid.NewString(), IsExclusive: true})
	t.Cleanup(func() {
		_, err := db.Exec("DELETE FROM groups WHERE id IN ($1, $2)", group.ID, private.ID)
		require.NoError(t, err)
	})
	cfg := &config.Config{}
	kr := NewAPIKeyRepository(c, db)
	users := NewUserRepository(c, db)
	billing := service.ProvideBillingCacheService(service.NewTeamGate(db), nil, nil, users, nil, kr, nil, nil, cfg, nil)
	defer billing.Stop()
	keys := service.ProvideAPIKeyService(kr, users, NewGroupRepository(c, db), nil, nil, nil, cfg, billing, nil)
	teams := service.NewTeamService(db, keys, billing, cfg)
	a := service.TeamActor{UserID: owner.ID}
	b := service.TeamActor{UserID: member.ID}
	admin := service.TeamActor{UserID: other.ID, Platform: true}
	id, err := teams.Create(ctx, owner.ID, service.TeamProfile{Name: "测试团队"})
	require.NoError(t, err)
	t.Cleanup(func() { cleanupTeamFixture(t, id, owner.ID, member.ID, other.ID) })
	check := func(query string, expect float64, args ...any) {
		t.Helper()
		var v float64
		require.NoError(t, db.QueryRow(query, args...).Scan(&v))
		require.Equal(t, expect, v)
	}
	list, err := teams.List(ctx, a, "", "", false, 1)
	require.NoError(t, err)
	require.Contains(t, string(list), "测试团队")
	_, err = teams.Detail(ctx, b, id)
	require.Error(t, err)
	_, err = teams.Invite(ctx, a, id, service.TeamInvite{Email: member.Email, Type: "direct", Role: "member", MaxUses: 1, Hours: 24})
	require.NoError(t, err)
	links, err := teams.Shortcuts(ctx, b, owner.ID)
	require.NoError(t, err)
	require.JSONEq(t, `{"pending":1,"items":[]}`, string(links), "a user always sees their own shortcuts")
	inbox, err := teams.Invitations(ctx, member.ID, "")
	require.NoError(t, err)
	var invites []struct{ ID int64 }
	require.NoError(t, json.Unmarshal(inbox, &invites))
	require.Len(t, invites, 1)
	_, err = teams.Respond(ctx, other.ID, invites[0].ID, "", true)
	require.Error(t, err)
	_, err = teams.Respond(ctx, member.ID, invites[0].ID, "", true)
	require.NoError(t, err)
	_, err = teams.Respond(ctx, member.ID, invites[0].ID, "", true)
	require.Error(t, err)
	links, err = teams.Shortcuts(ctx, admin, member.ID)
	require.NoError(t, err)
	require.Contains(t, string(links), "测试团队")
	detail, err := teams.Detail(ctx, b, id)
	require.NoError(t, err)
	require.NotContains(t, string(detail), "balance")
	require.NotContains(t, string(detail), owner.Email)
	_, err = teams.Ledger(ctx, b, id, 1)
	require.Error(t, err)
	transfer := service.TeamTransfer{Amount: decimal.NewFromInt(10), Ref: uuid.NewString()}
	require.Error(t, teams.Wallet(ctx, b, id, "deposit", transfer))
	var wg sync.WaitGroup
	errs := make([]error, 6)
	for i := range errs {
		wg.Go(func() { errs[i] = teams.Wallet(ctx, a, id, "deposit", transfer) })
	}
	wg.Wait()
	for _, e := range errs {
		require.NoError(t, e)
	}
	check("SELECT balance FROM users WHERE id=$1", 90, owner.ID)
	check("SELECT balance FROM teams WHERE id=$1", 10, id)
	require.Error(t, teams.Lifecycle(ctx, a, id, member.ID, false))
	require.Error(t, teams.Wallet(ctx, a, id, "withdraw", transfer))
	transfer.Ref = uuid.NewString()
	require.NoError(t, teams.Member(ctx, a, id, member.ID, service.TeamMemberChange{Role: "admin"}))
	require.Error(t, teams.Wallet(ctx, b, id, "deposit", transfer))
	require.Error(t, teams.Member(ctx, b, id, owner.ID, service.TeamMemberChange{Status: "removed"}))
	require.NoError(t, teams.Member(ctx, a, id, member.ID, service.TeamMemberChange{Role: "member"}))
	p := service.TeamKeyInput{Name: "test", Groups: []int64{private.ID}, Concurrency: 1}
	_, err = teams.Key(ctx, b, id, 0, "create", p)
	require.Error(t, err)
	p.Groups = []int64{group.ID}
	p.Quota = 2.25
	allow := false
	profile := service.TeamProfile{Name: "改名测试", MaxKeys: 2, MaxMembers: 2, AllowKeys: &allow}
	require.Error(t, teams.Save(ctx, b, id, profile))
	require.NoError(t, teams.Save(ctx, a, id, profile))
	_, err = teams.Key(ctx, b, id, 0, "create", p)
	require.ErrorIs(t, err, service.ErrTeamForbidden)
	allow = true
	require.NoError(t, teams.Save(ctx, a, id, profile))
	list, err = teams.List(ctx, admin, owner.Email, "active", false, 1)
	require.NoError(t, err)
	require.Contains(t, string(list), profile.Name)
	secret, err := teams.Key(ctx, b, id, 0, "create", p)
	require.NoError(t, err)
	key, err := keys.GetByKey(ctx, secret)
	require.NoError(t, err)
	require.True(t, key.IsTeam())
	_, err = keys.Update(ctx, key.ID, member.ID, service.UpdateAPIKeyRequest{})
	require.Error(t, err)
	require.Error(t, keys.Delete(ctx, key.ID, member.ID))
	personal, err := kr.(*apiKeyRepository).ListAllByUserID(ctx, member.ID, service.APIKeyListFilters{})
	require.NoError(t, err)
	require.Empty(t, personal)
	detail, err = teams.Detail(ctx, a, id)
	require.NoError(t, err)
	require.NotContains(t, string(detail), secret)
	_, err = teams.Key(ctx, a, id, key.ID, "rotate", p)
	require.ErrorIs(t, err, service.ErrTeamForbidden)
	old := secret
	secret, err = teams.Key(ctx, b, id, key.ID, "rotate", p)
	require.NoError(t, err)
	require.NotEqual(t, old, secret)
	_, err = keys.BeginTeamRequest(ctx, key, true)
	require.Error(t, err)
	key, err = keys.GetByKey(ctx, secret)
	require.NoError(t, err)
	// Exercise both public gateway authentication paths without forwarding a
	// request to a provider. This member has zero personal funds.
	router := gin.New()
	handle := func(c *gin.Context) {
		k, ok := middleware.GetAPIKeyFromContext(c)
		require.True(t, ok)
		require.True(t, k.IsTeam())
		require.NotNil(t, service.InflightReservationFromContext(c.Request.Context()))
		require.NoError(t, billing.CheckBillingEligibility(c.Request.Context(), k.User, k, k.Group, nil, k.Group.Platform))
		c.Status(204)
	}
	router.POST("/v1/messages", gin.HandlerFunc(middleware.NewAPIKeyAuthMiddleware(keys, nil, cfg)), handle)
	router.POST("/v1beta/models", middleware.APIKeyAuthGoogle(keys, cfg), handle)
	gateway := func(status int) {
		t.Helper()
		for _, path := range []string{"/v1/messages", "/v1beta/models"} {
			req := httptest.NewRequest("POST", path, nil)
			req.Header.Set("Authorization", "Bearer "+secret)
			res := httptest.NewRecorder()
			router.ServeHTTP(res, req)
			require.Equal(t, status, res.Code, res.Body.String())
		}
		check("SELECT count(*) FROM team_requests WHERE team_id=$1", 0, id)
	}
	gateway(204)
	require.NoError(t, teams.SetStatus(ctx, admin, id, "disabled"))
	gateway(403)
	_, err = keys.BeginTeamRequest(ctx, key, false)
	require.Error(t, err)
	require.NoError(t, teams.SetStatus(ctx, admin, id, "active"))
	res, err := keys.BeginTeamRequest(ctx, key, false)
	require.NoError(t, err)
	_, err = keys.BeginTeamRequest(ctx, key, false)
	require.Error(t, err)
	require.NoError(t, billing.ReserveTeamEstimate(service.WithInflightReservation(ctx, res), key, 1, true))
	require.Error(t, teams.Wallet(ctx, a, id, "withdraw", transfer))
	release := res.Acquire()
	res.HandlerDone()
	require.Error(t, teams.Lifecycle(ctx, a, id, 0, true))
	repo := NewUsageBillingRepository(c, db)
	cmd := &service.UsageBillingCommand{UserID: member.ID, APIKeyID: key.ID, TeamCost: 1.25, APIKeyQuotaCost: 1.25, RequestID: uuid.NewString()}
	result, err := repo.Apply(ctx, cmd)
	require.NoError(t, err)
	require.True(t, result.Applied)
	result, err = repo.Apply(ctx, cmd)
	require.NoError(t, err)
	require.False(t, result.Applied)
	release()
	check("SELECT balance FROM users WHERE id=$1", 0, member.ID)
	check("SELECT balance FROM teams WHERE id=$1", 8.75, id)
	check("SELECT quota_used FROM team_members WHERE team_id=$1 AND user_id=$2", 1.25, id, member.ID)
	limit := 1.25
	require.NoError(t, teams.Member(ctx, a, id, member.ID, service.TeamMemberChange{Quota: &limit}))
	_, err = keys.BeginTeamRequest(ctx, key, false)
	require.Error(t, err)
	require.NoError(t, teams.Member(ctx, a, id, member.ID, service.TeamMemberChange{Reset: true}))
	_, err = keys.BeginTeamRequest(ctx, key, true)
	require.NoError(t, err)
	profile.Daily = &limit
	require.NoError(t, teams.Save(ctx, a, id, profile))
	_, err = keys.BeginTeamRequest(ctx, key, false)
	require.ErrorIs(t, err, service.ErrInsufficientBalance)
	profile.Daily, profile.Monthly = nil, &limit
	require.NoError(t, teams.Save(ctx, a, id, profile))
	_, err = keys.BeginTeamRequest(ctx, key, false)
	require.ErrorIs(t, err, service.ErrInsufficientBalance)
	_, err = db.Exec("UPDATE teams SET usage_day=(now() AT TIME ZONE 'Asia/Shanghai')::date-40 WHERE id=$1", id)
	require.NoError(t, err)
	batch := func(amount float64) *service.BatchImageBalanceHoldCommand {
		t.Helper()
		batchID, err := service.NewBatchImageID()
		require.NoError(t, err)
		snap := &service.BatchImageBillingSnapshot{Team: true, GroupID: group.ID}
		job, err := NewBatchImageRepository(db).CreateBatchImageJob(ctx, service.CreateBatchImageJobParams{
			BatchID: batchID, UserID: member.ID, APIKeyID: &key.ID, Provider: service.BatchImageProviderGeminiAPI,
			Model: "gemini-2.5-flash-image", ItemCount: 1, HoldAmount: &amount, BillingSnapshot: snap,
		})
		require.NoError(t, err)
		require.Equal(t, snap, job.BillingSnapshot)
		return &service.BatchImageBalanceHoldCommand{BatchID: batchID, RequestID: service.BatchImageHoldRequestID(batchID),
			UserID: member.ID, APIKeyID: key.ID, HoldAmount: amount, BillingSnapshot: snap}
	}
	hold := batch(1)
	for range 2 {
		_, err = repo.ReserveBatchImageBalance(ctx, hold)
		require.NoError(t, err)
	}
	check("SELECT frozen_balance FROM teams WHERE id=$1", 1, id)
	_, err = keys.BeginTeamRequest(ctx, key, false)
	require.ErrorIs(t, err, service.ErrInsufficientBalance, "a $1 hold uses the last $1 on the key")
	check("SELECT balance FROM teams WHERE id=$1", 7.75, id)
	require.ErrorIs(t, teams.Lifecycle(ctx, a, id, 0, true), service.ErrTeamBusy)
	_, err = repo.ReserveBatchImageBalance(ctx, batch(0.5))
	require.Error(t, err)
	releaseBatch := func(h *service.BatchImageBalanceHoldCommand) {
		t.Helper()
		h.RequestID, h.RequestFingerprint = service.BatchImageReleaseRequestID(h.BatchID), ""
		_, err = repo.ReleaseBatchImageBalance(ctx, h)
		require.NoError(t, err)
	}
	releaseBatch(hold)
	check("SELECT balance FROM teams WHERE id=$1", 8.75, id)
	hold = batch(1)
	_, err = repo.ReserveBatchImageBalance(ctx, hold)
	require.NoError(t, err)
	hold.RequestID, hold.RequestFingerprint, hold.ActualAmount = service.BatchImageCaptureRequestID(hold.BatchID), "", 0.5
	for range 2 {
		_, err = repo.CaptureBatchImageBalance(ctx, hold)
		require.NoError(t, err)
	}
	releaseBatch(hold)
	check("SELECT balance FROM teams WHERE id=$1", 8.25, id)
	check("SELECT monthly_usage_usd FROM teams WHERE id=$1", 0.5, id)
	check("SELECT frozen_balance FROM teams WHERE id=$1", 0, id)
	check("SELECT frozen_usd FROM team_members WHERE team_id=$1 AND user_id=$2", 0, id, member.ID)
	check("SELECT balance FROM users WHERE id=$1", 0, member.ID)

	account := mustCreateAccount(t, c, &service.Account{Name: uuid.NewString()})
	t.Cleanup(func() {
		_, err := db.Exec("DELETE FROM accounts WHERE id=$1", account.ID)
		require.NoError(t, err)
	})
	logCall := func(uid, kid int64) {
		t.Helper()
		_, err = db.Exec(`INSERT INTO usage_logs(group_id,user_id,api_key_id,account_id,model,request_id,output_tokens,actual_cost)
		VALUES($1,$2,$3,$4,'team-model',$5,50,0.25)`, group.ID, uid, kid, account.ID, uuid.NewString())
		require.NoError(t, err)
	}
	logCall(member.ID, key.ID)
	ownerSecret, err := teams.Key(ctx, a, id, 0, "create", p)
	require.NoError(t, err)
	ownerKey, err := keys.GetByKey(ctx, ownerSecret)
	require.NoError(t, err)
	logCall(owner.ID, ownerKey.ID)
	// One member can use their remaining $0.50 even when the owner has
	// reserved more than that on another key.
	profile.Monthly = nil
	require.NoError(t, teams.Save(ctx, a, id, profile))
	ownerRes, err := keys.BeginTeamRequest(ctx, ownerKey, false)
	require.NoError(t, err)
	require.NoError(t, billing.ReserveTeamEstimate(service.WithInflightReservation(ctx, ownerRes), ownerKey, 1, true))
	memberRes, err := keys.BeginTeamRequest(ctx, key, false)
	require.NoError(t, err)
	memberCtx := service.WithInflightReservation(ctx, memberRes)
	require.ErrorIs(t, billing.ReserveTeamEstimate(memberCtx, key, 0.51, true), service.ErrInsufficientBalance)
	require.NoError(t, billing.ReserveTeamEstimate(memberCtx, key, 0.50, true))
	memberRes.HandlerDone()
	ownerRes.HandlerDone()
	usage, err := teams.Usage(ctx, b, id, owner.ID, "team-model", "", "", 1)
	require.NoError(t, err)
	var stats struct{ Total, Tokens int }
	require.NoError(t, json.Unmarshal(usage, &stats))
	require.Equal(t, 1, stats.Total)
	require.Equal(t, 50, stats.Tokens)
	require.NoError(t, teams.Member(ctx, a, id, member.ID, service.TeamMemberChange{Status: "suspended"}))
	gateway(403)
	_, err = keys.BeginTeamRequest(ctx, key, true)
	require.Error(t, err)
	require.NoError(t, teams.Member(ctx, a, id, member.ID, service.TeamMemberChange{Status: "removed"}))
	_, err = keys.GetByKey(ctx, secret)
	require.Error(t, err)
	usage, err = teams.Usage(ctx, admin, id, 0, "", "", "", 1)
	require.NoError(t, err)
	require.NoError(t, json.Unmarshal(usage, &stats))
	require.Equal(t, 2, stats.Total, "removed member's charges must remain visible to managers")
	_, err = teams.Ledger(ctx, admin, id, 1)
	require.NoError(t, err)
	require.NoError(t, teams.Lifecycle(ctx, a, id, 0, true))
	check("SELECT balance FROM users WHERE id=$1", 98.25, owner.ID)
	require.Error(t, teams.Lifecycle(ctx, a, id, 0, true))
	_, err = teams.Detail(ctx, admin, id)
	require.NoError(t, err)
}

func TestTeamInviteLastSeat(t *testing.T) {
	c := testEntClient(t)
	ctx := t.Context()
	a := mustCreateUser(t, c, &service.User{})
	actor := service.TeamActor{UserID: a.ID}
	s := service.NewTeamService(integrationDB, nil, nil, nil)
	id, err := s.Create(ctx, a.ID, service.TeamProfile{Name: "one seat", MaxMembers: 2})
	require.NoError(t, err)
	userIDs := []int64{a.ID}
	t.Cleanup(func() { cleanupTeamFixture(t, id, userIDs...) })
	token, err := s.Invite(ctx, actor, id, service.TeamInvite{Type: "link", Role: "member", MaxUses: 1, Hours: 1})
	require.NoError(t, err)
	var wg sync.WaitGroup
	results := make(chan int64, 4)
	for range 4 {
		u := mustCreateUser(t, c, &service.User{})
		userIDs = append(userIDs, u.ID)
		wg.Go(func() {
			if _, err := s.Respond(ctx, u.ID, 0, token, true); err == nil {
				results <- u.ID
			}
		})
	}
	wg.Wait()
	require.Len(t, results, 1)
	winner := <-results
	require.NoError(t, s.Lifecycle(ctx, actor, id, winner, false))
	require.Error(t, s.Lifecycle(ctx, actor, id, 0, true))
	require.NoError(t, s.Lifecycle(ctx, service.TeamActor{UserID: winner}, id, 0, true))
}

func TestTeamWalletAndReadmission(t *testing.T) {
	c, ctx := testEntClient(t), t.Context()
	owner := mustCreateUser(t, c, &service.User{Balance: 20})
	user := mustCreateUser(t, c, &service.User{})
	a, b := service.TeamActor{UserID: owner.ID}, service.TeamActor{UserID: user.ID}
	admin := service.TeamActor{UserID: mustCreateUser(t, c, &service.User{}).ID, Platform: true}
	s := service.NewTeamService(integrationDB, nil, nil, nil)
	id, err := s.Create(ctx, a.UserID, service.TeamProfile{Name: "wallet"})
	require.NoError(t, err)
	t.Cleanup(func() { cleanupTeamFixture(t, id, owner.ID, user.ID, admin.UserID) })
	for _, v := range []string{"0", "-1", "0.000000001", "21"} {
		require.Error(t, s.Wallet(ctx, a, id, "deposit", service.TeamTransfer{Ref: uuid.NewString(), Amount: decimal.RequireFromString(v)}))
	}
	transfer := service.TeamTransfer{Amount: decimal.NewFromInt(5), Ref: uuid.NewString()}
	require.Error(t, s.Wallet(ctx, admin, id, "admin_adjust", transfer))
	transfer.Note = "test adjustment"
	for range 2 {
		require.NoError(t, s.Wallet(ctx, admin, id, "admin_adjust", transfer))
	}
	transfer.Ref = uuid.NewString()
	transfer.Amount = transfer.Amount.Neg()
	require.NoError(t, s.Wallet(ctx, admin, id, "admin_adjust", transfer))
	transfer.Amount = decimal.RequireFromString("0.12345678")
	transfer.Ref = uuid.NewString()
	require.NoError(t, s.Wallet(ctx, a, id, "deposit", transfer))
	transfer.Ref = uuid.NewString()
	require.NoError(t, s.Wallet(ctx, a, id, "withdraw", transfer))
	var balance float64
	require.NoError(t, integrationDB.QueryRow("SELECT balance FROM users WHERE id=$1", owner.ID).Scan(&balance))
	require.Equal(t, 20.0, balance)
	token, err := s.Invite(ctx, a, id, service.TeamInvite{Type: "link", Role: "member", MaxUses: 5, Hours: 24})
	require.NoError(t, err)
	preview, err := s.Invitations(ctx, user.ID, token)
	require.NoError(t, err)
	var invites []struct{ ID int64 }
	require.NoError(t, json.Unmarshal(preview, &invites))
	require.Len(t, invites, 1)
	_, err = s.Respond(ctx, b.UserID, 0, token, true)
	require.NoError(t, err)
	require.NoError(t, s.Member(ctx, b, id, b.UserID, service.TeamMemberChange{Status: "removed"}))
	_, err = s.Respond(ctx, b.UserID, 0, token, true)
	require.ErrorIs(t, err, service.ErrTeamInvitation)
	require.NoError(t, s.Revoke(ctx, a, id, invites[0].ID))
	_, err = s.Respond(ctx, admin.UserID, 0, token, true)
	require.ErrorIs(t, err, service.ErrTeamInvitation)
	_, err = s.Invite(ctx, a, id, service.TeamInvite{Type: "direct", Role: "member", Email: user.Email, MaxUses: 1, Hours: 24})
	require.NoError(t, err)
	inbox, err := s.Invitations(ctx, user.ID, "")
	require.NoError(t, err)
	require.NoError(t, json.Unmarshal(inbox, &invites))
	require.Len(t, invites, 1)
	_, err = s.Respond(ctx, b.UserID, invites[0].ID, "", true)
	require.NoError(t, err)
	require.NoError(t, s.Lifecycle(ctx, a, id, b.UserID, false))
	require.Error(t, s.Wallet(ctx, a, id, "deposit", transfer))
}
