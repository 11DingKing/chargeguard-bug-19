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
	_ = json.NewEncoder(w).Encode(map[string]string{"result": idempotencyStore.Resolve(input)})
}
