package repository

import (
	"encoding/json"
	"fmt"
	"testing"

	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/stretchr/testify/require"
)

func TestOpenAIQualityScopePostgresManualScheduling(t *testing.T) {
	for _, mode := range []string{"legacy", "selected", "unselected", "mixed", "empty", "corrupt", "invalid_proxy"} {
		for _, bulk := range []bool{false, true} {
			t.Run(fmt.Sprintf("%s/bulk=%v", mode, bulk), func(t *testing.T) {
				repo, db, account, origin := newRescueTerminationPostgres(t)
				_, err := db.Exec(`DELETE FROM openai_downgrade_probe_states WHERE account_id=$1`, account.ID)
				require.NoError(t, err)
				selected := []int64{origin}
				if mode == "unselected" || mode == "corrupt" || mode == "invalid_proxy" {
					selected = []int64{account.GroupIDs[0]}
				} else if mode == "empty" {
					selected = []int64{}
				}
				if mode != "legacy" {
					payload, err := json.Marshal(map[string]any{"quality_protected_group_ids": selected})
					require.NoError(t, err)
					_, err = db.Exec(`INSERT INTO settings(key,value) VALUES('openai_operations',$1)`, string(payload))
					require.NoError(t, err)
				}
				original := []int64{origin}
				if mode == "mixed" {
					group, err := repo.client.Group.Create().SetName("ordinary").SetPlatform(service.PlatformOpenAI).Save(t.Context())
					require.NoError(t, err)
					original = append(original, group.ID)
					payload, err := json.Marshal(original)
					require.NoError(t, err)
					_, err = db.Exec(`UPDATE accounts SET extra=jsonb_set(extra,'{openai_rescue_lane,orig_group_ids}',$2::jsonb) WHERE id=$1`, account.ID, string(payload))
					require.NoError(t, err)
				}
				if mode == "corrupt" {
					_, err := db.Exec(`UPDATE accounts SET extra=extra #- '{openai_rescue_lane,orig_group_ids}' WHERE id=$1`, account.ID)
					require.NoError(t, err)
				}
				if mode == "invalid_proxy" {
					proxy, err := repo.client.Proxy.Create().SetName("invalid").SetProtocol("http").SetHost("127.0.0.1").SetPort(1).SetStatus("inactive").Save(t.Context())
					require.NoError(t, err)
					_, err = db.Exec(`UPDATE accounts SET proxy_id=$2 WHERE id=$1`, account.ID, proxy.ID)
					require.NoError(t, err)
				}
				_, err = db.Exec(`UPDATE accounts SET schedulable=false WHERE id=$1`, account.ID)
				require.NoError(t, err)
				before, err := repo.GetByID(t.Context(), account.ID)
				require.NoError(t, err)
				enabled := true
				if bulk {
					_, err = repo.BulkUpdate(t.Context(), []int64{account.ID}, service.AccountBulkUpdate{Schedulable: &enabled, ManualScheduling: true})
				} else {
					err = repo.SetSchedulable(t.Context(), account.ID, true)
				}
				allowed := mode == "unselected" || mode == "mixed" || mode == "empty"
				if allowed {
					require.NoError(t, err)
				} else {
					require.Error(t, err)
				}
				current, err := repo.GetByID(t.Context(), account.ID)
				require.NoError(t, err)
				require.Equal(t, allowed, current.Schedulable)
				require.Equal(t, before.Priority, current.Priority)
				if !allowed {
					require.Equal(t, before.Extra, current.Extra)
					require.Equal(t, before.GroupIDs, current.GroupIDs)
					return
				}
				require.ElementsMatch(t, original, current.GroupIDs)
				require.Nil(t, current.Extra["openai_rescue_lane"])
				require.True(t, service.OpenAIRescueManuallyTerminated(current))
				var scheduled int
				require.NoError(t, db.QueryRow(`SELECT count(*) FROM openai_downgrade_probe_states WHERE account_id=$1`, account.ID).Scan(&scheduled))
				require.Zero(t, scheduled)
				require.Nil(t, current.Extra["openai_rescue_rescued_at"])
			})
		}
	}
}
