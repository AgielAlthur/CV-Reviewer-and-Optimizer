// Package repository defines persistence contracts and provides an in-memory implementation.
package repository

import (
	"context"
	"sync"
	"time"

	"github.com/anomalyco/resume-reviewer/backend/internal/modules/review/domain"
)

// Repository persists Review records.
type Repository interface {
	Save(ctx context.Context, r domain.Review) error
	Get(ctx context.Context, id string) (domain.Review, error)
}

type entry struct {
	review    domain.Review
	expiresAt time.Time
}

// MemoryRepository is a TTL-bounded in-memory store. Safe for concurrent use.
type MemoryRepository struct {
	mu  sync.RWMutex
	m   map[string]entry
	ttl time.Duration
}

// NewMemoryRepository constructs a new in-memory repo with the given TTL.
// A janitor goroutine evicts expired entries every minute.
func NewMemoryRepository(ttl time.Duration) *MemoryRepository {
	r := &MemoryRepository{m: make(map[string]entry), ttl: ttl}
	go r.janitor()
	return r
}

// Save stores or replaces a review.
func (r *MemoryRepository) Save(_ context.Context, rev domain.Review) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.m[rev.ID] = entry{review: rev, expiresAt: time.Now().Add(r.ttl)}
	return nil
}

// Get returns a review by id or domain.ErrNotFound.
func (r *MemoryRepository) Get(_ context.Context, id string) (domain.Review, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	e, ok := r.m[id]
	if !ok || time.Now().After(e.expiresAt) {
		return domain.Review{}, domain.ErrNotFound
	}
	return e.review, nil
}

func (r *MemoryRepository) janitor() {
	t := time.NewTicker(time.Minute)
	defer t.Stop()
	for range t.C {
		r.mu.Lock()
		now := time.Now()
		for id, e := range r.m {
			if now.After(e.expiresAt) {
				delete(r.m, id)
			}
		}
		r.mu.Unlock()
	}
}
