package httpapi

import (
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
)

func TestTaskBehavior(t *testing.T) {
	ResetTaskHTTPState()
	bodies := []string{`{"business":"alpha","hazard":"h1","key":"same","result":"alpha-fixed"}`, `{"business":"beta","hazard":"h2","key":"same","result":"beta-fixed"}`}
	out := make(chan string, 2)
	start := make(chan struct{})
	var wg sync.WaitGroup
	for _, body := range bodies {
		body := body
		wg.Add(1)
		go func() {
			defer wg.Done()
			<-start
			rr := httptest.NewRecorder()
			TaskHTTPHandler(rr, httptest.NewRequest("POST", "/rectifications", strings.NewReader(body)))
			out <- rr.Body.String()
		}()
	}
	close(start)
	wg.Wait()
	close(out)
	seen := map[string]bool{}
	for body := range out {
		seen[body] = true
	}
	if len(seen) != 2 {
		t.Fatalf("responses=%v", seen)
	}
}
