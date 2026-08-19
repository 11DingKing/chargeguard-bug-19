package charging

import (
	"sync"
)

type IdempotencyRequest struct {
	Business string
	Method   string
	Path     string
	Hazard   string
	Key      string
	Result   string
}
type IdempotencyStore struct {
	values map[string]string
	mu     sync.Mutex
}

func NewIdempotencyStore() *IdempotencyStore { return &IdempotencyStore{values: map[string]string{}} }
func (s *IdempotencyStore) Resolve(r IdempotencyRequest) string {
	s.mu.Lock()
	defer s.mu.Unlock()
	scope := r.Business + "|" + r.Method + "|" + r.Path + "|" + r.Hazard + "|" + r.Key
	if value, ok := s.values[scope]; ok {
		return value
	}

	s.values[scope] = r.Result
	return r.Result
}
