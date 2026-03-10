package main

import (
	"auth-test/auth"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"

	"github.com/joho/godotenv"
	"golang.org/x/oauth2"
)

func main() {
	godotenv.Load()

	var yandexOauth = auth.New(oauth2.Config{
		ClientID:     os.Getenv("YANDEX_CLIENT_ID"),
		ClientSecret: os.Getenv("YANDEX_CLIENT_SECRET"),
		Endpoint: oauth2.Endpoint{
			AuthURL:   "https://oauth.yandex.ru/authorize",
			TokenURL:  "https://oauth.yandex.ru/token",
			AuthStyle: oauth2.AuthStyleInParams,
		},
		RedirectURL: os.Getenv("YANDEX_REDIRECT_URI"),
	})

	var githubOauth = auth.New(oauth2.Config{
		ClientID:     os.Getenv("GITHUB_CLIENT_ID"),
		ClientSecret: os.Getenv("GITHUB_CLIENT_SECRET"),
		Endpoint: oauth2.Endpoint{
			AuthURL:   "https://github.com/login/oauth/authorize",
			TokenURL:  "https://github.com/login/oauth/access_token",
			AuthStyle: oauth2.AuthStyleInParams,
		},
		RedirectURL: os.Getenv("GITHUB_REDIRECT_URI"),
	})

	mux := http.NewServeMux()

	mux.HandleFunc("GET /oauth/yandex", func(w http.ResponseWriter, r *http.Request) {
		yandexOauth.Redirect(w, r, "")
	})

	mux.HandleFunc("GET /oauth/yandex/callback", func(w http.ResponseWriter, r *http.Request) {
		if err := yandexOauth.ExchangeToken(r.Context(), r.URL.Query().Get("code")); err != nil {
			http.Error(w, err.Error(), 500)
			return
		}
		fmt.Fprintf(w, "ok")
	})

	mux.HandleFunc("GET /oauth/github", func(w http.ResponseWriter, r *http.Request) {
		githubOauth.Redirect(w, r, "")
	})

	mux.HandleFunc("GET /oauth/github/callback", func(w http.ResponseWriter, r *http.Request) {
		if err := githubOauth.ExchangeToken(r.Context(), r.URL.Query().Get("code")); err != nil {
			http.Error(w, err.Error(), 500)
			return
		}
		fmt.Fprintf(w, "ok")
	})

	mux.HandleFunc("GET /user/yandex", func(w http.ResponseWriter, r *http.Request) {
		req, err := http.NewRequest("GET", "https://login.yandex.ru/info", nil)
		if err != nil {
			http.Error(w, err.Error(), 500)
			return
		}

		resp, err := yandexOauth.Client(r.Context()).Do(req)
		if err != nil {
			http.Error(w, err.Error(), 500)
			return
		}
		defer resp.Body.Close()

		w.Header().Set("Content-Type", "application/json")
		io.Copy(w, resp.Body)
	})

	mux.HandleFunc("GET /user/github", func(w http.ResponseWriter, r *http.Request) {
		req, err := http.NewRequest("GET", "https://api.github.com/user", nil)
		if err != nil {
			http.Error(w, err.Error(), 500)
			return
		}

		resp, err := githubOauth.Client(r.Context()).Do(req)
		if err != nil {
			http.Error(w, err.Error(), 500)
			return
		}
		defer resp.Body.Close()

		w.Header().Set("Content-Type", "application/json")
		io.Copy(w, resp.Body)
	})

	if err := http.ListenAndServe(":5000", mux); err != nil {
		log.Fatalf("failed to start http server: %v", err)
	}
}
