package main

import (
	"encoding/json"
	"net/http"
)

func newRouter() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /hello", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		if err := json.NewEncoder(w).Encode(map[string]string{"message": "Hello, world!"}); err != nil {
			http.Error(w, "failed to encode response", http.StatusInternalServerError)
		}
	})
	return mux
}
