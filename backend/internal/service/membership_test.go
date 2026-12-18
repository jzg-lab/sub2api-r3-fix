//go:build unit

package service

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestMembershipLevelValidation(t *testing.T) {
	valid := MembershipLevel{ID: "base", Name: "Starter", Color: "#123abc", Icon: "star"}
	next := MembershipLevel{ID: "paid", Name: "Paid", Color: "#123abc", Icon: "diamond", Threshold: 100, Reward: 2.01, Rate: 0.25}
	cfg := MembershipConfig{Levels: []MembershipLevel{valid, next}}
	require.NoError(t, cfg.validate())
	for _, change := range []func(*MembershipLevel){
		func(l *MembershipLevel) { l.Threshold = 0 },
		func(l *MembershipLevel) { l.ID = "base" },
		func(l *MembershipLevel) { l.Reward = 0.001 },
		func(l *MembershipLevel) { l.Rate = 101 },
		func(l *MembershipLevel) { l.Rate = -1 },
		func(l *MembershipLevel) { l.Color = "not a color" },
	} {
		cfg.Levels[1] = next
		change(&cfg.Levels[1])
		require.Error(t, cfg.validate())
	}
	cfg.Levels[1] = next
	cfg.Levels[0].Reward = 5
	require.Error(t, cfg.validate())
	cfg.Levels[0] = valid
	cfg.Menu = []MembershipMenuItem{{Path: "/vip", Group: "benefits"}, {Path: "/vip", Group: "work"}}
	require.Error(t, cfg.validate())
}
