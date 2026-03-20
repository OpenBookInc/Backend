package handler

import (
	"net/http"

	"github.com/openbook/app-server/internal/respond"
)

type appConfigResponse struct {
	SupabaseURL            string `json:"supabaseUrl"`
	SupabasePublishableKey string `json:"supabasePublishableKey"`
}

func AppConfig(supabaseURL, supabasePublishableKey string) http.HandlerFunc {
	resp := appConfigResponse{
		SupabaseURL:            supabaseURL,
		SupabasePublishableKey: supabasePublishableKey,
	}

	return func(w http.ResponseWriter, r *http.Request) {
		respond.JSON(w, resp)
	}
}
