package charging

import (
	"runtime"
)

type IdempotencyRequest struct {
	Business string
	Method   string
	Path     string
	Hazard   string
	Key      string
	Result   string
}
type IdempotencyStore struct{ values map[string]string }

func NewIdempotencyStore() *IdempotencyStore { return &IdempotencyStore{values: map[string]string{}} }
func (s *IdempotencyStore) Resolve(r IdempotencyRequest) string {
	scope := r.Key
	if value, ok := s.values[scope]; ok {
		return value
	}
	runtime.Gosched()
	s.values[scope] = r.Result
	return r.Result
}
