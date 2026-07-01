package json

import (
	"encoding/json"
	"log"
	"net/http"

	"github.com/tim8912097887-sys/web_scraper/internal/shared/response"
)

func ErrorJson(w http.ResponseWriter, status int, code string, message string) {
	w.Header().Set("Content-Type", "application/json")
	payload, err := json.Marshal(response.NewErrorResponse(code, message))
	if err != nil {
		log.Printf("Failed to marshal error response: %v", err)
		w.WriteHeader(500)
		w.Write([]byte(err.Error()))
		return
	}
	w.WriteHeader(status)
	w.Write(payload)
}