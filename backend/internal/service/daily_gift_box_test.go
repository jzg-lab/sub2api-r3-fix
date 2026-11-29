package service

import (
	"github.com/stretchr/testify/require"
	"testing"
)

func TestDailySurpriseDistribution(t *testing.T) {
	tiers := map[string]int{}
	rates := map[int64]int{}
	for i := int64(0); i < surpriseDrawSize; i++ {
		tier, rate := surpriseRate(i)
		tiers[tier]++
		rates[rate]++
	}
	require.Equal(t, map[string]int{"daily": 105600, "double": 4290, "rare": 99, "hidden": 11}, tiers)
	for i := int64(100); i <= 110; i++ {
		require.Equal(t, 9600, rates[i])
	}
	require.Equal(t, 4290, rates[200])
	require.Equal(t, 99, rates[500])
	require.Equal(t, 11, rates[1000])
}
