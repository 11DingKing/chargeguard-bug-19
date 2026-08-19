package httpapi

import (
	"chargeguard/internal/charging"
	"encoding/json"
	"net/http"
)

var idempotencyStore = charging.NewIdempotencyStore()

func ResetTaskHTTPState() { idempotencyStore = charging.NewIdempotencyStore() }
func TaskHTTPHandler(w http.ResponseWriter, r *http.Request) {
	var input charging.IdempotencyRequest
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		http.Error(w, "invalid JSON", 400)
		return
	}
	input.Method = r.Method
	input.Path = r.URL.Path
	if input.Business == "" || input.Hazard == "" || input.Key == "" {
		http.Error(w, "idempotency scope required", http.StatusBadRequest)
		return
	}
	w.Header().Set("Vary", "Idempotency-Key")
	_ = json.NewEncoder(w).Encode(map[string]string{"business": input.Business, "hazard": input.Hazard, "result": idempotencyStore.Resolve(input)})
}
