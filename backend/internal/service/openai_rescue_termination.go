package service

import (
	"encoding/json"
	"errors"
	"fmt"

	infraerrors "github.com/Wei-Shaw/sub2api/internal/pkg/errors"
)

const OpenAIRescueTerminatedAtExtraKey = "openai_rescue_terminated_at"

var ErrOpenAIRescueTerminated = infraerrors.Conflict("OPENAI_RESCUE_TERMINATED", "account retains a legacy rescue termination flag")

func OpenAIRescueManuallyTerminated(account *Account) bool {
	return account != nil && account.Extra[OpenAIRescueTerminatedAtExtraKey] != nil
}

func OpenAIRescueOriginalGroups(raw any) ([]int64, error) {
	fields, ok := raw.(map[string]any)
	if !ok {
		return nil, errors.New("rescue original group snapshot is invalid")
	}
	originalGroups, present := fields["orig_group_ids"]
	if !present {
		return nil, errors.New("rescue original group snapshot is missing")
	}
	groupJSON, err := json.Marshal(originalGroups)
	if err != nil {
		return nil, fmt.Errorf("rescue original group snapshot: %w", err)
	}
	var groupIDs []int64
	if err := json.Unmarshal(groupJSON, &groupIDs); err != nil {
		return nil, fmt.Errorf("rescue original group snapshot: %w", err)
	}
	if groupIDs == nil {
		return nil, errors.New("rescue original group snapshot must be an array")
	}
	seen := make(map[int64]bool, len(groupIDs))
	for _, id := range groupIDs {
		if id <= 0 || seen[id] {
			return nil, errors.New("rescue original group snapshot contains an invalid or duplicate group ID")
		}
		seen[id] = true
	}
	return groupIDs, nil
}

var ErrOpenAIReenableBlocked = infraerrors.Conflict("OPENAI_LEGACY_GROUP_LOCKED", "account retains a legacy rescue group lock")
