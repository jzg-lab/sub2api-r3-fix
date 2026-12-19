package service

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestOpenAIRescueGroupChangesRejectedBeforeWrites(t *testing.T) {
	for _, path := range []string{"admin_single", "account_single", "bulk"} {
		t.Run(path, func(t *testing.T) {
			repo := &upstreamBillingProbeAdminRepo{upstreamBillingProbeAccountRepo: &upstreamBillingProbeAccountRepo{accounts: map[int64]*Account{
				1: {ID: 1, Name: "original", Platform: PlatformOpenAI, Type: AccountTypeOAuth, Status: StatusActive,
					GroupIDs: []int64{99}, Extra: map[string]any{openAIRescueLaneExtraKey: "malformed marker still owns groups"}},
			}}}
			groups, name := []int64{}, "edited"
			var err error
			switch path {
			case "admin_single":
				_, err = (&adminServiceImpl{accountRepo: repo}).UpdateAccount(t.Context(), 1, &UpdateAccountInput{Name: name, GroupIDs: &groups})
			case "account_single":
				_, err = NewAccountService(repo, nil).Update(t.Context(), 1, UpdateAccountRequest{Name: &name, GroupIDs: &groups})
			case "bulk":
				_, err = (&adminServiceImpl{accountRepo: repo}).BulkUpdateAccounts(t.Context(), &BulkUpdateAccountsInput{AccountIDs: []int64{1}, GroupIDs: &groups, SkipMixedChannelCheck: true})
			}
			require.ErrorIs(t, err, ErrOpenAIRescueGroupLocked)
			require.Equal(t, "original", repo.accounts[1].Name)
			require.Empty(t, repo.bulkUpdates)
		})
	}
	account := &Account{GroupIDs: []int64{2, 3}, Extra: map[string]any{openAIRescueLaneExtraKey: map[string]any{}}}
	require.NoError(t, ValidateOpenAIRescueGroupEdit(account, []int64{3, 2}))
	require.ErrorIs(t, ValidateOpenAIRescueGroupEdit(account, []int64{2, 2}), ErrOpenAIRescueGroupLocked)
	account.Extra[openAIRescueLaneExtraKey] = nil
	require.NoError(t, ValidateOpenAIRescueGroupEdit(account, []int64{}))
}
