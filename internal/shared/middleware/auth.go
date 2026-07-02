package middleware

import (
	"net/http"
	"strings"

	"github.com/tim8912097887-sys/web_scraper/internal/db/queries"
	"github.com/tim8912097887-sys/web_scraper/internal/shared/json"
)

type AuthMiddlewareType func(authHandler AuthHandler, db *queries.Queries) http.HandlerFunc

type AuthHandler func(w http.ResponseWriter,r *http.Request, user queries.User)

func AuthMiddleware(authHandler AuthHandler, db *queries.Queries) http.HandlerFunc {

	return func(w http.ResponseWriter, r *http.Request) {

		apiKeyToken := r.Header.Get("Authorization")
		if apiKeyToken == "" {
			json.ErrorJson(w, http.StatusUnauthorized, "UNAUTHORIZED", "Missing Authorization header")
			return
		}

		parts := strings.Split(apiKeyToken, " ")

		if len(parts) != 2 || parts[0] != "ApiKey" {
			json.ErrorJson(w, http.StatusUnauthorized, "UNAUTHORIZED", "Invalid Authorization header")
			return
		}

        apiKey := parts[1]
		
		user, err := db.GetUserByAPIKey(r.Context(), apiKey)
		if err != nil {
			json.ErrorJson(w, http.StatusUnauthorized, "UNAUTHORIZED", "Invalid API key")
			return
		}
		authHandler(w, r, user)
	}
}