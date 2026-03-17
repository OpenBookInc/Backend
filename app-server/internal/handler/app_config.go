package handler

import (
	"encoding/json"
	"net/http"
)

type appConfigResponse struct {
	SupabaseURL     string `json:"supabaseUrl"`
	SupabasePublishableKey string `json:"supabasePublishableKey"`
}

func AppConfig(supabaseURL, supabasePublishableKey string) http.HandlerFunc {
	resp := appConfigResponse{
		SupabaseURL:            supabaseURL,
		SupabasePublishableKey: supabasePublishableKey,
	}

	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(resp)
	}
}
