package service

import (
	"maps"
	"strings"
)

// StripOpenAIRescueManagedExtra protects rescue state at admin write boundaries.
// Legacy flags may only be cleared by the existing explicit scheduling transaction.
func StripOpenAIRescueManagedExtra(incoming map[string]any) map[string]any {
	extra := maps.Clone(incoming)
	for key := range extra {
		if strings.HasPrefix(key, "openai_rescue_") {
			delete(extra, key)
		}
	}
	return extra
}

func PreserveOpenAIRescueManagedExtra(current, incoming map[string]any) map[string]any {
	extra := StripOpenAIRescueManagedExtra(incoming)
	if extra == nil {
		extra = make(map[string]any)
	}
	for key, value := range current {
		if strings.HasPrefix(key, "openai_rescue_") {
			extra[key] = value
		}
	}
	return extra
}

const (
	openAIRescueLaneExtraKey             = "openai_rescue_lane"
	openAIRescueSuspectedExtraKey        = "openai_rescue_suspected"
	OpenAIDowngradeSolFallbackExtraKey   = "openai_downgrade_sol_fallback"
	OpenAIDowngradeQualificationExtraKey = "openai_downgrade_qualification"
)

// Keep existing account restrictions when upgrading from an older release.
func isOpenAIDowngradeSolFallbackAccount(account *Account) bool {
	if account == nil || len(account.Extra) == 0 {
		return false
	}
	value, ok := account.Extra[OpenAIDowngradeSolFallbackExtraKey]
	if !ok {
		return false
	}
	switch typed := value.(type) {
	case bool:
		return typed
	case string:
		return strings.EqualFold(strings.TrimSpace(typed), "true")
	default:
		return false
	}
}

func isOpenAIDowngradeSolModel(model string) bool {
	model = strings.ToLower(strings.TrimSpace(model))
	return model == "gpt-5.6-sol" || strings.HasPrefix(model, "gpt-5.6-sol-")
}

func GetOpenAIRescueSuspected(account *Account) bool {
	if account == nil || len(account.Extra) == 0 {
		return false
	}
	value, ok := account.Extra[openAIRescueSuspectedExtraKey]
	if !ok {
		return false
	}
	switch typed := value.(type) {
	case bool:
		return typed
	case string:
		return strings.EqualFold(strings.TrimSpace(typed), "true")
	}
	return false
}
