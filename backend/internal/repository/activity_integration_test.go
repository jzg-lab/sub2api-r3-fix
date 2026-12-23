//go:build integration

package repository

import (
	"sync"
	"testing"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/config"
	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/google/uuid"
	"github.com/stretchr/testify/require"
)

func TestActivityCampaignPublication(t *testing.T) {
	ctx := t.Context()
	db := integrationDB
	client := testEntClient(t)
	actor := mustCreateUser(t, client, &service.User{Role: service.RoleAdmin})
	g := mustCreateGroup(t, client, &service.Group{Name: uuid.NewString(), RateMultiplier: 1})
	svc := service.NewActivityService(db, &config.Config{})
	cfg := service.ActivityTemplate()
	cfg.Title = uuid.NewString()
	cfg.StartsAt = time.Now().Add(-time.Hour).UTC().Truncate(time.Second)
	cfg.EndsAt = cfg.StartsAt.Add(48 * time.Hour)
	draft, err := svc.Change(ctx, actor.ID, 0, service.ActivityChange{Action: "save", Config: cfg})
	require.NoError(t, err)
	require.Equal(t, "draft", draft.Phase)
	require.True(t, draft.Hidden)
	t.Cleanup(func() {
		for _, q := range []string{"DELETE FROM activity_revisions WHERE campaign_id=$1", "DELETE FROM activity_campaigns WHERE id=$1"} {
			_, err := db.Exec(q, draft.ID)
			require.NoError(t, err)
		}
		_, err := db.Exec("DELETE FROM groups WHERE id=$1", g.ID)
		require.NoError(t, err)
		_, err = db.Exec("DELETE FROM users WHERE id=$1", actor.ID)
		require.NoError(t, err)
	})
	list, err := svc.List(ctx, actor.ID, false)
	require.NoError(t, err)
	require.Nil(t, list.Template)
	for _, v := range list.Items {
		require.NotEqual(t, draft.ID, v.ID)
	}
	admin, err := svc.List(ctx, actor.ID, true)
	require.NoError(t, err)
	require.NotNil(t, admin.Template)
	require.NotEmpty(t, admin.Items)
	cfg.GroupID = g.ID
	change := service.ActivityChange{Revision: 1, Action: "publish", Config: cfg}
	_, err = db.Exec("UPDATE groups SET status='inactive' WHERE id=$1", g.ID)
	require.NoError(t, err)
	_, err = svc.Change(ctx, actor.ID, draft.ID, change)
	require.ErrorIs(t, err, service.ErrActivityGroup)
	_, err = db.Exec("UPDATE groups SET status='active' WHERE id=$1", g.ID)
	require.NoError(t, err)
	var wg sync.WaitGroup
	var errs [2]error
	for i := range errs {
		wg.Add(1)
		go func() {
			defer wg.Done()
			_, errs[i] = svc.Change(ctx, actor.ID, draft.ID, change)
		}()
	}
	wg.Wait()
	require.ElementsMatch(t, []error{nil, service.ErrActivityStale}, errs[:])
	list, err = svc.List(ctx, actor.ID, false)
	require.NoError(t, err)
	var current service.Activity
	for _, v := range list.Items {
		if v.ID == draft.ID {
			current = v
		}
	}
	require.Equal(t, "active", current.Phase)
	require.False(t, current.Hidden)
	require.Equal(t, g.Name, current.GroupName)
	require.Equal(t, cfg.Rules, current.Rules)
	cfg.EndsAt = cfg.EndsAt.Add(time.Hour)
	cfg.Budget++
	newer, err := svc.Change(ctx, actor.ID, draft.ID, service.ActivityChange{Action: "save", Revision: 2, Config: cfg})
	require.NoError(t, err)
	require.Equal(t, int64(3), newer.Revision)
	var count int
	require.NoError(t, db.QueryRow("SELECT count(*) FROM activity_revisions WHERE campaign_id=$1 AND changed_by=$2", draft.ID, actor.ID).Scan(&count))
	require.Equal(t, 3, count)
}

func TestActivityHiddenPublicationAndPreview(t *testing.T) {
	f := newActivityFixture(t, false, 0)
	ctx := t.Context()
	c := service.ActivityTemplate()
	c.GroupID = f.group
	c.StartsAt, c.EndsAt = time.Now().Add(time.Hour), time.Now().Add(72*time.Hour)
	a, err := f.Change(ctx, f.actor, 0, service.ActivityChange{Action: "save", Config: c})
	require.NoError(t, err)
	t.Cleanup(func() {
		_, err := integrationDB.Exec("DELETE FROM activity_revisions WHERE campaign_id=$1", a.ID)
		require.NoError(t, err)
		_, err = integrationDB.Exec("DELETE FROM activity_campaigns WHERE id=$1", a.ID)
		require.NoError(t, err)
	})
	run := func(action string) {
		t.Helper()
		next, err := f.Change(ctx, f.actor, a.ID, service.ActivityChange{Action: action, Revision: a.Revision, Config: c})
		require.NoError(t, err)
		a = next
	}
	run("publish_hidden")
	require.True(t, a.Hidden)
	require.Equal(t, "upcoming", a.Phase)
	_, err = f.Public(ctx, a.ID)
	require.ErrorIs(t, err, service.ErrActivityMissing)
	require.ErrorIs(t, f.Join(ctx, a.ID, f.inviter, activityBrowser(1)), service.ErrActivityMissing)
	run("show")
	pub, err := f.Public(ctx, a.ID)
	require.NoError(t, err)
	require.Equal(t, "upcoming", pub.Phase)
	require.False(t, pub.Hidden)
	require.ErrorIs(t, f.Join(ctx, a.ID, f.inviter, activityBrowser(1)), service.ErrActivityUnavailable)
	run("hide")
	_, err = f.Change(ctx, f.actor, a.ID, service.ActivityChange{Action: "show", Revision: a.Revision - 1})
	require.ErrorIs(t, err, service.ErrActivityStale)
	c.Budget++
	run("save")
	require.True(t, a.Hidden)
	var hidden []bool
	rows, err := integrationDB.Query(`SELECT (snapshot->>'hidden')::boolean FROM activity_revisions WHERE campaign_id=$1 ORDER BY revision`, a.ID)
	require.NoError(t, err)
	defer func() { _ = rows.Close() }()
	for rows.Next() {
		var value bool
		require.NoError(t, rows.Scan(&value))
		hidden = append(hidden, value)
	}
	require.NoError(t, rows.Err())
	require.Equal(t, []bool{true, true, false, true, true}, hidden)
}
