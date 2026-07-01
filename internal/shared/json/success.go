package json

import (
	"encoding/json"
	"log"
	"net/http"

	"github.com/tim8912097887-sys/web_scraper/internal/shared/response"
)

func SuccessJson(w http.ResponseWriter, status int, data any) {
	w.Header().Set("Content-Type", "application/json")
	payload, err := json.Marshal(response.NewSuccessResponse(data))
	if err != nil {
		log.Printf("Failed to marshal success response: %v", err)
		w.WriteHeader(500)
		w.Write([]byte(err.Error()))
		return
	}
	w.WriteHeader(status)
	w.Write(payload)
}