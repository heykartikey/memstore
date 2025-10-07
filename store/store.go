package store

import (
	"container/heap"
	"sync"
	"time"

	"github.com/heykartikey/memstore/entities"
)

type Store struct {
	DB         *sync.Map
	KeyExpiry  MinHeap
	ExpiryChan chan<- ExpiringKey
}

func NewStore() *Store {
	expiryChan := make(chan ExpiringKey, 1000)

	store := &Store{
		DB:         &sync.Map{},
		KeyExpiry:  MinHeap{},
		ExpiryChan: expiryChan,
	}

	heap.Init(&store.KeyExpiry)

	go cleanupExpiredKeys(store, expiryChan)
	return store
}

func cleanupExpiredKeys(store *Store, ch <-chan ExpiringKey) {
	ticker := time.NewTicker(30 * time.Second)
	defer ticker.Stop()

	for {
		select {
		case <-ticker.C:
			for store.KeyExpiry.Len() > 0 {
				min := store.KeyExpiry[0]

				if v, ok := store.DB.Load(min.Key); ok {
					entry, ok := v.(entities.Entry)

					if !ok {
						heap.Pop(&store.KeyExpiry)
						continue
					}

					// if the key was later persisted, its TTL would be zero
					// so we skip deleting such keys from the store but remove
					// from heap since it's not an expiring key
					if entry.ExpiresAt.IsZero() {
						heap.Pop(&store.KeyExpiry)
						continue
					}
				}

				if time.Now().Before(min.ExpiresAt) {
					break
				}

				heap.Pop(&store.KeyExpiry)
				store.DB.Delete(min.Key)
			}

		case v := <-ch:
			heap.Push(&store.KeyExpiry, v)
		}
	}
}
