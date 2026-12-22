package service

import (
	"sync"
	"time"
)

// Wallet activity is a transient UI hint. No history, amounts or request data
// are kept, and a slow browser never holds up settlement.
var walletActivity = struct {
	sync.RWMutex
	listeners map[int64]map[chan time.Time]struct{}
	count     int
}{listeners: make(map[int64]map[chan time.Time]struct{})}

func SubscribeWalletActivity(userID int64) (<-chan time.Time, func()) {
	w := &walletActivity
	w.Lock()
	defer w.Unlock()
	group := w.listeners[userID]
	if userID <= 0 || len(group) >= 4 || w.count >= 4096 {
		return nil, nil
	}
	if group == nil {
		group = make(map[chan time.Time]struct{})
		w.listeners[userID] = group
	}
	ch := make(chan time.Time, 1)
	group[ch] = struct{}{}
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

func notifyWalletSpend(userID int64) {
	w := &walletActivity
	w.RLock()
	defer w.RUnlock()
	for ch := range w.listeners[userID] {
		select {
		case ch <- time.Now():
		default:
		}
	}
}
