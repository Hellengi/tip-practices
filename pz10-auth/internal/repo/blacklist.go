package repo

import (
	"sync"
	"time"
)

type Blacklist struct {
	mu   sync.Mutex
	list map[string]time.Time
}

func NewBlacklist() *Blacklist {
	return &Blacklist{list: map[string]time.Time{}}
}

func (b *Blacklist) Revoke(id string, exp time.Time) bool {
	b.mu.Lock()
	defer b.mu.Unlock()
	now := time.Now()
	for k, e := range b.list {
		if e.Before(now) {
			delete(b.list, k)
		}
	}
	if _, used := b.list[id]; used {
		return false
	}
	b.list[id] = exp
	return true
}
