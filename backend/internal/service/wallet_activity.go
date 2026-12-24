package service

import (
	"sync"
	"time"
)

// WalletSnapshot is read under the same row lock as the debit, then published
// only after commit. A batch publishes its final state, never a running balance.
type WalletSnapshot struct {
	Balance       float64 `json:"balance"`
	FrozenBalance float64 `json:"frozen_balance"`
	UpdatedUS     int64   `json:"wallet_updated_us"`
}

type WalletActivity struct {
	At     time.Time
	Wallet *WalletSnapshot
}

// Only live subscribers hold a pending update. No replay on reconnect.
var walletActivity = struct {
	sync.Mutex
	listeners map[int64]map[chan WalletActivity]int64
	count     int
}{listeners: make(map[int64]map[chan WalletActivity]int64)}

func SubscribeWalletActivity(userID int64) (<-chan WalletActivity, func()) {
	w := &walletActivity
	w.Lock()
	defer w.Unlock()
	group := w.listeners[userID]
	if userID <= 0 || len(group) >= 4 || w.count >= 4096 {
		return nil, nil
	}
	if group == nil {
		group = make(map[chan WalletActivity]int64)
		w.listeners[userID] = group
	}
	ch := make(chan WalletActivity, 1)
	group[ch] = 0
	w.count++
	return ch, sync.OnceFunc(func() {
		w.Lock()
		defer w.Unlock()
		delete(group, ch)
		w.count--
		if len(group) == 0 {
			delete(w.listeners, userID)
		}
	})
}

func notifyWalletSpend(userID int64, snapshot *WalletSnapshot) {
	w := &walletActivity
	w.Lock()
	defer w.Unlock()
	group := w.listeners[userID]
	for ch, last := range group {
		if snapshot != nil {
			if snapshot.UpdatedUS <= last {
				continue
			}
			group[ch] = snapshot.UpdatedUS
			// Publishers are serialized. Replace the queued update during cooldown.
			select {
			case <-ch:
			default:
			}
		}
		select {
		case ch <- WalletActivity{At: time.Now(), Wallet: snapshot}:
		default:
		}
	}
}
