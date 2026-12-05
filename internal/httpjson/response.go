package httpjson

import (
	"encoding/json"
	"log"
	"net/http"
)

func SendJSON(w http.ResponseWriter, status int, data any) {
	body, err := json.Marshal(data)
	if err != nil {
		log.Printf("sendJSON: could not convert to JSON: %v", err)
		http.Error(w, "internal server error", http.StatusInternalServerError) // proper 500
		return
	}

	w.Header().Set("Content-Type", "application/json") // 2. headers + status
	w.WriteHeader(status)

	_, err = w.Write(body) // 3. send the body
	if err != nil {
		log.Printf("sendJSON: could not send response: %v", err)
	}
}
