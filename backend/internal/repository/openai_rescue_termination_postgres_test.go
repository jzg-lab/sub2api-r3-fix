package repository

import (
	"context"
	"database/sql"
	"fmt"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/stretchr/testify/require"
)

func newRescueGraduationPostgres(t *testing.T) (*accountRepository, *sql.DB, *service.Account, int64) {
	t.Helper()
	repo, db, account := newOAuthReauthorizationPostgres(t)
	migration, err := os.ReadFile(filepath.Join("..", "..", "migrations", "237_openai_downgrade_probe.sql"))
	require.NoError(t, err)
	_, err = db.Exec(string(migration))
	require.NoError(t, err)
	for _, name := range []string{"239_openai_probe_ownership.sql", "241_openai_probe_turn_state_len.sql", "247_probe_auth_strikes.sql"} {
		migration, err := os.ReadFile(filepath.Join("..", "..", "migrations", name))
		require.NoError(t, err)
		_, err = db.Exec(string(migration))
		require.NoError(t, err)
	}
	origin, err := repo.client.Group.Create().SetName("original").SetPlatform(service.PlatformOpenAI).Save(t.Context())
	require.NoError(t, err)
	rescue, err := repo.client.Group.Create().SetName("rescue").SetPlatform(service.PlatformOpenAI).Save(t.Context())
	require.NoError(t, err)
	extra := map[string]any{"openai_rescue_lane": map[string]any{
		"entered_at": time.Now().UTC().Format(time.RFC3339Nano), "orig_group_ids": []int64{origin.ID},
	}, "custom": "before"}
	_, err = repo.client.Account.UpdateOneID(account.ID).SetPlatform(service.PlatformOpenAI).
		SetStatus(service.StatusActive).SetExtra(extra).SetSchedulable(true).
		SetCredentials(map[string]any{"email": "rescue@example.test"}).Save(t.Context())
	require.NoError(t, err)
	_, err = repo.client.AccountGroup.Create().SetAccountID(account.ID).SetGroupID(rescue.ID).SetPriority(1).Save(t.Context())
	require.NoError(t, err)
	_, err = db.Exec(`INSERT INTO openai_downgrade_probe_states(account_id) VALUES($1)`, account.ID)
	require.NoError(t, err)
	account, err = repo.GetByID(t.Context(), account.ID)
	require.NoError(t, err)
	return repo, db, account, origin.ID
}

func TestOpenAIRescuePostgresManualEnableCannotBypassRescue(t *testing.T) {
	for _, stopped := range []bool{false, true} {
		for _, action := range []string{"single", "bulk", "manual_bulk", "internal_sync"} {
			t.Run(fmt.Sprintf("stopped=%v/%s", stopped, action), func(t *testing.T) {
				repo, db, account, _ := newRescueTerminationPostgres(t)
				_, err := db.Exec(`UPDATE accounts SET schedulable=false WHERE id=$1`, account.ID)
				require.NoError(t, err)
				if stopped {
					_, err = db.Exec(`UPDATE accounts SET extra=(extra - 'openai_rescue_lane') || '{"openai_rescue_terminated_at":"legacy"}'::jsonb WHERE id=$1`, account.ID)
					require.NoError(t, err)
				}
				before, err := repo.GetByID(t.Context(), account.ID)
				require.NoError(t, err)
				enabled := true
				switch action {
				case "single":
					err = repo.SetSchedulable(t.Context(), account.ID, true)
				case "internal_sync":
					next := *before
					next.Schedulable = true
					err = repo.Update(t.Context(), &next)
				default:
					_, err = repo.BulkUpdate(t.Context(), []int64{account.ID}, service.AccountBulkUpdate{Schedulable: &enabled, ManualScheduling: action == "manual_bulk"})
				}
				if stopped {
					require.ErrorIs(t, err, service.ErrOpenAIRescueTerminated)
				} else {
					require.ErrorIs(t, err, service.ErrOpenAIReenableBlocked)
				}
				after, err := repo.GetByID(t.Context(), account.ID)
				require.NoError(t, err)
				require.Equal(t, before, after)
			})
		}
	}
}

func TestOpenAIRescuePostgresOrdinaryEditWaitsAndRollsBack(t *testing.T) {
	for _, failure := range []bool{false, true} {
		t.Run(fmt.Sprint(failure), func(t *testing.T) {
			repo, db, account, _ := newRescueTerminationPostgres(t)
			ctx, cancel := context.WithTimeout(t.Context(), 10*time.Second)
			defer cancel()
			writer, err := db.BeginTx(ctx, nil)
			require.NoError(t, err)
			defer func() { _ = writer.Rollback() }()
			var pid int
			require.NoError(t, writer.QueryRowContext(ctx, `SELECT pg_backend_pid()`).Scan(&pid))
			_, err = writer.ExecContext(ctx, `UPDATE accounts SET schedulable=false WHERE id=$1`, account.ID)
			require.NoError(t, err)
			if failure {
				_, err = db.Exec(`CREATE FUNCTION reject_edit_outbox() RETURNS trigger LANGUAGE plpgsql AS
					$$ BEGIN RAISE EXCEPTION 'injected edit failure'; END $$;
					CREATE TRIGGER reject_edit_outbox BEFORE INSERT ON scheduler_outbox FOR EACH ROW EXECUTE FUNCTION reject_edit_outbox();`)
				require.NoError(t, err)
			}
			name := account.Name
			account.Name = "concurrent stale edit"
			finished := make(chan error, 1)
			go func() { finished <- repo.UpdateWithAccountBillingSettings(ctx, account, nil, nil, nil, nil) }()
			require.Eventually(t, func() bool {
				var blocked bool
				err := db.QueryRowContext(ctx, `SELECT EXISTS(SELECT 1 FROM pg_stat_activity WHERE $1=ANY(pg_blocking_pids(pid)))`, pid).Scan(&blocked)
				return err == nil && blocked
			}, 3*time.Second, 10*time.Millisecond)
			require.NoError(t, writer.Commit())
			err = <-finished
			if failure {
				require.ErrorContains(t, err, "injected edit failure")
			} else {
				require.NoError(t, err)
				name = account.Name
			}
			current, err := repo.GetByID(ctx, account.ID)
			require.NoError(t, err)
			require.False(t, current.Schedulable)
			require.Equal(t, name, current.Name)
			var events int
			require.NoError(t, db.QueryRow(`SELECT COUNT(*) FROM scheduler_outbox`).Scan(&events))
			if failure {
				require.Zero(t, events)
			} else {
				require.Equal(t, 1, events)
			}
		})
	}
}

func newRescueTerminationPostgres(t *testing.T) (*accountRepository, *sql.DB, *service.Account, int64) {
	t.Helper()
	repo, db, account, origin := newRescueGraduationPostgres(t)
	for _, name := range []string{"240_openai_probe_rate_limit_streak.sql"} {
		migration, err := os.ReadFile(filepath.Join("..", "..", "migrations", name))
		require.NoError(t, err)
		_, err = db.Exec(string(migration))
		require.NoError(t, err)
	}
	return repo, db, account, origin
}

func TestOpenAIRescuePostgresGroupEditIsAtomic(t *testing.T) {
	for _, scenario := range []string{"change", "clear", "unchanged", "bulk", "after_exit", "rollback"} {
		t.Run(scenario, func(t *testing.T) {
			repo, db, account, origin := newRescueTerminationPostgres(t)
			requested := []int64{origin}
			if scenario == "clear" {
				requested = []int64{}
			}
			if scenario == "unchanged" {
				requested = account.GroupIDs
			}
			if scenario == "after_exit" || scenario == "rollback" {
				_, err := db.Exec(`UPDATE accounts SET extra=(extra - 'openai_rescue_lane') || '{"openai_rescue_terminated_at":"legacy"}'::jsonb WHERE id=$1`, account.ID)
				require.NoError(t, err)
				account, err = repo.GetByID(t.Context(), account.ID)
				require.NoError(t, err)
				requested = []int64{}
			}
			if scenario == "rollback" {
				_, err := db.Exec(`CREATE FUNCTION reject_groups() RETURNS trigger LANGUAGE plpgsql AS
					$$ BEGIN RAISE EXCEPTION 'injected group failure'; END $$;
					CREATE TRIGGER reject_group_write BEFORE DELETE ON account_groups FOR EACH ROW EXECUTE FUNCTION reject_groups();`)
				require.NoError(t, err)
			}
			beforeName := account.Name
			account.Name = "must commit with groups"
			var err error
			var ordinaryID int64
			if scenario == "bulk" {
				ordinary, createErr := repo.client.Account.Create().SetName("ordinary").SetPlatform(service.PlatformAnthropic).SetType(service.AccountTypeAPIKey).SetCredentials(map[string]any{}).Save(t.Context())
				require.NoError(t, createErr)
				ordinaryID = ordinary.ID
				_, err = repo.BulkUpdateWithAccountGroups(t.Context(), []int64{ordinaryID, account.ID}, service.AccountBulkUpdate{Name: &account.Name}, requested)
			} else {
				err = repo.UpdateWithAccountGroups(t.Context(), account, requested, nil, nil, nil, nil)
			}
			if scenario == "unchanged" || scenario == "after_exit" {
				require.NoError(t, err)
			} else if scenario == "rollback" {
				require.ErrorContains(t, err, "injected group failure")
			} else {
				require.ErrorIs(t, err, service.ErrOpenAIRescueGroupLocked)
			}
			current, getErr := repo.GetByID(t.Context(), account.ID)
			require.NoError(t, getErr)
			if err == nil {
				require.Equal(t, account.Name, current.Name)
				require.ElementsMatch(t, requested, current.GroupIDs)
			} else {
				require.Equal(t, beforeName, current.Name)
				require.Equal(t, account.GroupIDs, current.GroupIDs)
			}
			if ordinaryID > 0 {
				ordinary, err := repo.GetByID(t.Context(), ordinaryID)
				require.NoError(t, err)
				require.Equal(t, "ordinary", ordinary.Name)
				require.Empty(t, ordinary.GroupIDs)
			}
		})
	}
}
