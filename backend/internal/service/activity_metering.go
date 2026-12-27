package service

import (
	"encoding/json"
	"math"
)

const tokenRateBase = 10_000

// Nil is the original, unweighted rule, including all already-issued campaigns.
type ActivityTokenRates struct {
	Input      int64 `json:"input"`
	Output     int64 `json:"output"`
	CacheWrite int64 `json:"cache_write"`
	CacheRead  int64 `json:"cache_read"`
}

func (r *ActivityTokenRates) Effective() ActivityTokenRates {
	if r == nil {
		return ActivityTokenRates{tokenRateBase, tokenRateBase, tokenRateBase, tokenRateBase}
	}
	return *r
}

func (r *ActivityTokenRates) valid() bool {
	v := r.Effective()
	for _, rate := range [...]int64{v.Input, v.Output, v.CacheWrite, v.CacheRead} {
		if rate < 1 || rate > 100*tokenRateBase {
			return false
		}
	}
	return true
}

func (r *ActivityTokenRates) Scan(src any) error {
	data, ok := src.([]byte)
	if !ok {
		return ErrActivityInvalid
	}
	if err := json.Unmarshal(data, r); err != nil {
		return err
	}
	if !r.valid() {
		return ErrActivityInvalid
	}
	return nil
}

type ActivityTokenCharge struct {
	Rates   ActivityTokenRates `json:"rates"`
	Raw     int64              `json:"raw"`
	Due     int64              `json:"due"`
	Debited int64              `json:"debited"`
	Issue   string             `json:"issue,omitempty"`
}

// Split before multiplication, keep the fractional parts and round up only
// once per request. Neither retries nor the number of lots affect the result.
func (r *ActivityTokenRates) Charge(cmd *UsageBillingCommand) (ActivityTokenCharge, error) {
	c := ActivityTokenCharge{Rates: r.Effective()}
	if !r.valid() {
		return c, ErrUsageBillingRequestConflict
	}
	amounts := [...]int{cmd.InputTokens, cmd.OutputTokens, cmd.CacheCreationTokens, cmd.CacheReadTokens}
	rates := [...]int64{c.Rates.Input, c.Rates.Output, c.Rates.CacheWrite, c.Rates.CacheRead}
	var fraction int64
	for i, value := range amounts {
		n, rate := int64(value), rates[i]
		if n < 0 || n > math.MaxInt64-c.Raw || n/tokenRateBase > (math.MaxInt64-c.Due)/rate {
			return c, ErrUsageBillingRequestConflict
		}
		c.Raw += n
		c.Due += n / tokenRateBase * rate
		fraction += n % tokenRateBase * rate
	}
	extra := (fraction + tokenRateBase - 1) / tokenRateBase
	if extra > math.MaxInt64-c.Due {
		return c, ErrUsageBillingRequestConflict
	}
	c.Due += extra
	if cmd.ActivityUsageInconsistent {
		c.Issue = "inconsistent"
		c.Due = 0
	} else if c.Raw == 0 {
		c.Issue = "missing"
	}
	return c, nil
}
