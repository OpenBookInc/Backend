package main

import (
	"bytes"
	"embed"
	"encoding/json"
	"flag"
	"fmt"
	"html/template"
	"io"
	"io/fs"
	"log"
	"net/http"

	envloader "github.com/openbook/shared/envloader"
)

//go:embed static
var staticFiles embed.FS

func main() {
	envFile := flag.String("env", "", "path to .env file (default: .env)")
	flag.Parse()

	if err := envloader.LoadEnvFile(*envFile); err != nil {
		log.Fatalf("failed to load .env: %v", err)
	}

	if err := envloader.ValidateRequired([]string{"WEB_PORT", "APP_SERVER_PORT"}); err != nil {
		log.Fatalf("missing required env vars: %v", err)
	}

	port, _ := envloader.GetEnvAsString("WEB_PORT", true)
	appServerPort, _ := envloader.GetEnvAsString("APP_SERVER_PORT", true)
	defaultEmail, _ := envloader.GetEnvAsString("DEFAULT_USER_EMAIL", false)
	defaultPassword, _ := envloader.GetEnvAsString("DEFAULT_USER_PASSWORD", false)

	// Parse the index.html template (needs {{.AppServerURL}} substitution)
	tmplContent, err := staticFiles.ReadFile("static/index.html")
	if err != nil {
		log.Fatalf("failed to read index.html: %v", err)
	}
	indexTmpl := template.Must(template.New("index").Parse(string(tmplContent)))

	// Serve index.html at root with template data
	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/" {
			http.NotFound(w, r)
			return
		}
		data := map[string]string{
			"AppServerURL":    fmt.Sprintf("http://localhost:%s", appServerPort),
			"DefaultEmail":    defaultEmail,
			"DefaultPassword": defaultPassword,
		}
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		indexTmpl.Execute(w, data)
	})

	// Serve static assets (CSS, JS)
	staticFS, err := fs.Sub(staticFiles, "static")
	if err != nil {
		log.Fatalf("failed to create static sub-filesystem: %v", err)
	}
	http.Handle("/static/", http.StripPrefix("/static/", http.FileServer(http.FS(staticFS))))

	// Generic Supabase auth proxy — avoids CORS issues when calling Supabase from browser.
	// Accepts a JSON body with:
	//   supabaseUrl  — base Supabase URL
	//   anonKey      — publishable API key
	//   endpoint     — Supabase auth path (e.g. /auth/v1/signup, /auth/v1/token?grant_type=password, /auth/v1/logout)
	//   bearerToken  — (optional) access token for endpoints that require it (e.g. logout)
	//   body         — (optional) JSON object to send as the request body
	http.HandleFunc("/api/supabase-auth", handleSupabaseAuth)

	addr := fmt.Sprintf(":%s", port)
	log.Printf("backend-tester running at http://localhost:%s", port)
	if err := http.ListenAndServe(addr, nil); err != nil {
		log.Fatalf("server error: %v", err)
	}
}

func handleSupabaseAuth(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var req struct {
		SupabaseURL string          `json:"supabaseUrl"`
		AnonKey     string          `json:"anonKey"`
		Endpoint    string          `json:"endpoint"`
		BearerToken string          `json:"bearerToken"`
		Body        json.RawMessage `json:"body"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "invalid request body", http.StatusBadRequest)
		return
	}

	if req.SupabaseURL == "" || req.AnonKey == "" || req.Endpoint == "" {
		http.Error(w, "supabaseUrl, anonKey, and endpoint are required", http.StatusBadRequest)
		return
	}

	targetURL := req.SupabaseURL + req.Endpoint

	var bodyReader io.Reader
	if len(req.Body) > 0 && string(req.Body) != "{}" {
		bodyReader = bytes.NewReader(req.Body)
	}

	proxyReq, err := http.NewRequest("POST", targetURL, bodyReader)
	if err != nil {
		http.Error(w, "failed to create request", http.StatusInternalServerError)
		return
	}
	proxyReq.Header.Set("Content-Type", "application/json")
	proxyReq.Header.Set("apikey", req.AnonKey)
	if req.BearerToken != "" {
		proxyReq.Header.Set("Authorization", "Bearer "+req.BearerToken)
	}

	resp, err := http.DefaultClient.Do(proxyReq)
	if err != nil {
		http.Error(w, fmt.Sprintf("supabase request failed: %v", err), http.StatusBadGateway)
		return
	}
	defer resp.Body.Close()

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(resp.StatusCode)
	io.Copy(w, resp.Body)
}
