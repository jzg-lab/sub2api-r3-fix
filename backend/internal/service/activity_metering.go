package service

import (
	"encoding/json"
	"math"
)

const tokenRateBase = 10_000

// Thresholds run from highest to lowest. BelowRate covers all remaining requests.
type ActivityCacheTier struct {
	Threshold int64 `json:"threshold"`
	Rate      int64 `json:"rate"`
}

// Nil is the original, unweighted rule, including all already-issued campaigns.
type ActivityTokenRates struct {
	Input      int64 `json:"input,omitempty"`
	Output     int64 `json:"output,omitempty"`
	CacheWrite int64 `json:"cache_write,omitempty"`
	CacheRead  int64 `json:"cache_read,omitempty"`

	// Mutually exclusive with per-counter weights. All three fields use basis points.
	CacheThreshold int64               `json:"cache_threshold,omitempty"`
	BelowRate      int64               `json:"below_rate,omitempty"`
	HitRate        int64               `json:"hit_rate,omitempty"`
	CacheTiers     []ActivityCacheTier `json:"cache_tiers,omitempty"`
}

func (r *ActivityTokenRates) Effective() ActivityTokenRates {
	if r == nil {
		return ActivityTokenRates{Input: tokenRateBase, Output: tokenRateBase, CacheWrite: tokenRateBase, CacheRead: tokenRateBase}
	}
	return *r
}

func (r *ActivityTokenRates) valid() bool {
	v := r.Effective()
	if v.CacheTiers != nil {
		if len(v.CacheTiers) != 4 || v.CacheThreshold != 0 || v.HitRate != 0 || v.Input != 0 || v.Output != 0 || v.CacheWrite != 0 || v.CacheRead != 0 {
			return false
		}
		prev := ActivityCacheTier{Threshold: tokenRateBase + 1, Rate: 1}
		for _, tier := range v.CacheTiers {
			if tier.Threshold <= 0 || tier.Threshold >= prev.Threshold || tier.Rate < prev.Rate {
				return false
			}
			prev = tier
		}
		return v.BelowRate >= prev.Rate && v.BelowRate <= 100*tokenRateBase
	}
	if v.CacheThreshold != 0 || v.BelowRate != 0 || v.HitRate != 0 {
		return v.CacheThreshold > 0 && v.CacheThreshold <= tokenRateBase &&
			v.HitRate > 0 && v.HitRate <= v.BelowRate && v.BelowRate <= 100*tokenRateBase &&
			v.Input == 0 && v.Output == 0 && v.CacheWrite == 0 && v.CacheRead == 0
	}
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
	var rates ActivityTokenRates
	if err := json.Unmarshal(data, &rates); err != nil {
		return err
	}
	if !rates.valid() {
		return ErrActivityInvalid
	}
	*r = rates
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
	for _, value := range amounts {
		n := int64(value)
		if n < 0 || n > math.MaxInt64-c.Raw {
			return c, ErrUsageBillingRequestConflict
		}
		c.Raw += n
	}
	if c.Rates.BelowRate > 0 {
		tiers := c.Rates.CacheTiers
		if tiers == nil {
			tiers = []ActivityCacheTier{{c.Rates.CacheThreshold, c.Rates.HitRate}}
		}
		// Use the unrounded input-side hit ratio. Split before multiplying to avoid overflow.
		contextTokens := c.Raw - int64(cmd.OutputTokens)
		rate := c.Rates.BelowRate
		for _, tier := range tiers {
			minRead := contextTokens/tokenRateBase*tier.Threshold + (contextTokens%tokenRateBase*tier.Threshold+tokenRateBase-1)/tokenRateBase
			if contextTokens > 0 && int64(cmd.CacheReadTokens) >= minRead {
				rate = tier.Rate
				break
			}
		}
		rates = [4]int64{rate, rate, rate, rate}
	}
	var fraction int64
	for i, value := range amounts {
		n, rate := int64(value), rates[i]
		if n/tokenRateBase > (math.MaxInt64-c.Due)/rate {
			return c, ErrUsageBillingRequestConflict
		}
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
