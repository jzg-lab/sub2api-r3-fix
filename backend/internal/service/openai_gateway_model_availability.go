package service

import (
	"context"
	"strings"
	"time"
)

// DiagnoseModelAvailabilityForPlatform reports whether the requested model
// is configured to be served by any persistently eligible OpenAI-compatible
// account in the group for the given platform (e.g. PlatformOpenAI,
// PlatformGrok). The platform scopes the candidate pool so distinct
// OpenAI-compatible platforms do not cross-contaminate diagnosis results.
// The query bypasses scheduler snapshots and ignores transient runtime state.
//
// Safe to call on the error path: returns {true,true} on any internal
// failure or when the inputs preclude meaningful diagnosis (empty model,
// nil service), so callers stay on the 503 fallback branch.
func (s *OpenAIGatewayService) DiagnoseModelAvailabilityForPlatform(
	ctx context.Context,
	groupID *int64,
	requestedModel string,
	platform string,
) ModelAvailabilityDiagnosis {
	if s == nil {
		return ModelAvailabilityDiagnosis{HasAccountsInPool: true, HasModelSupport: true}
	}
	requestedModel = strings.TrimSpace(requestedModel)
	if requestedModel == "" {
		return ModelAvailabilityDiagnosis{HasAccountsInPool: true, HasModelSupport: true}
	}
	if s.accountRepo == nil {
		return ModelAvailabilityDiagnosis{HasAccountsInPool: true, HasModelSupport: true}
	}

	poolActive := openAICompositePoolActive(ctx)
	var platforms []string
	cachePlatform := NormalizeOpenAICompatiblePlatform(platform)
	if poolActive {
		platforms = activeCompositePoolPlatformsForDiagnosis(ctx)
		if len(platforms) == 0 {
			return ModelAvailabilityDiagnosis{HasAccountsInPool: true, HasModelSupport: true}
		}
		cachePlatform = "pool:" + strings.Join(platforms, ",")
	} else {
		platforms = []string{cachePlatform}
	}

	queryGroupID := groupID
	includeGrouped := false
	if s.cfg.UsesSharedSimpleModePool() {
		queryGroupID = nil
		includeGrouped = true
	}
	key := modelAvailabilityDiagnosisCacheKey{
		platform:   cachePlatform,
		model:      requestedModel,
		noGroup:    queryGroupID == nil,
		grouped:    includeGrouped,
		contextKey: modelAvailabilityDiagnosisContextKey(ctx),
	}
	if queryGroupID != nil {
		key.groupID = *queryGroupID
	}
	return s.modelAvailabilityDiagCache.getOrLoad(key, func() (ModelAvailabilityDiagnosis, bool) {
		accounts, err := s.accountRepo.ListModelAvailabilityCandidates(ctx, queryGroupID, platforms, includeGrouped)
		if err != nil {
			// A lookup failure must preserve the 503 fallback and retry on the next request.
			return ModelAvailabilityDiagnosis{HasAccountsInPool: true, HasModelSupport: true}, false
		}

		diag := ModelAvailabilityDiagnosis{}
		var earliestRecovery time.Duration
		hasUncooledCandidate := false
		for i := range accounts {
			account := &accounts[i]
			diag.HasAccountsInPool = true
			if isRetiredOpenAISubscriptionModel(account, resolveOpenAIAccountUpstreamModelForRequest(account, requestedModel, false)) {
				diag.HasRetiredSubscriptionModel = true
			}
			supported := account.IsModelSupported(requestedModel)
			if poolActive {
				supported = openAISchedulingModelSupported(ctx, account, requestedModel, false)
			}
			if !supported {
				continue
			}
			diag.HasModelSupport = true
			if remaining := accountCooldownRemaining(ctx, account, requestedModel); remaining > 0 {
				if earliestRecovery == 0 || remaining < earliestRecovery {
					earliestRecovery = remaining
				}
			} else {
				hasUncooledCandidate = true
			}
		}
		if hasUncooledCandidate {
			earliestRecovery = 0
		}
		diag.RetryAfterSeconds = ceilRetryAfterSeconds(earliestRecovery, DownstreamRetryAfterMaxSeconds(s.cfg))
		return diag, true
	})
}
