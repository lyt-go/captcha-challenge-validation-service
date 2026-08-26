package runtimeflow

import (
	"errors"
	"sync"
)

var ErrResourcesBusy = errors.New("verification resources are busy")

type LeasePool struct {
	mu       sync.Mutex
	open     int
	max      int
	closeErr error
}

func NewLeasePool(max int, closeErr error) *LeasePool {
	return &LeasePool{max: max, closeErr: closeErr}
}

type Lease struct {
	pool *LeasePool
	once sync.Once
}

func (p *LeasePool) Acquire() (*Lease, error) {
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.open >= p.max {
		return nil, ErrResourcesBusy
	}
	p.open++
	return &Lease{pool: p}, nil
}

func (l *Lease) Close() error {
	l.once.Do(func() {
		l.pool.mu.Lock()
		l.pool.open--
		l.pool.mu.Unlock()
	})
	return l.pool.closeErr
}

func (p *LeasePool) Open() int {
	p.mu.Lock()
	defer p.mu.Unlock()
	return p.open
}
