package event

import (
	"encoding/json"
	"io"
	"net"
	"net/http"
	"strings"
	"time"
)

type loginEventRequest struct {
	AccountIdentifier string `json:"account_identifier"`
	IPAddress         string `json:"ip_address"`
	Success           *bool  `json:"success"`
}

// event ingestion api
func IngestHandler() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}
		//limit the requested body size
		r.Body = http.MaxBytesReader(w, r.Body, 1024*1024)

		//decode the incoming JSON
		var req loginEventRequest

		decoder := json.NewDecoder(r.Body)
		decoder.DisallowUnknownFields()

		if err := decoder.Decode(&req); err != nil {
			http.Error(w, "invalid JSON request", http.StatusBadRequest)
			return
		}

		//reject additional JSON values
		if err := decoder.Decode(&struct{}{}); err != io.EOF {
			http.Error(w, "request must only contain JSON objects", http.StatusBadRequest)
			return
		}
		//validate the account identifier
		req.AccountIdentifier = strings.TrimSpace(req.AccountIdentifier)

		if req.AccountIdentifier == "" || len(req.AccountIdentifier) > 320 {
			http.Error(w, "invalid account identifier", http.StatusBadRequest)
			return
		}
		//valid ip
		if net.ParseIP(req.IPAddress) == nil {
			http.Error(w, "invalid IP", http.StatusBadRequest)
			return
		}
		//valid succes
		if req.Success == nil {
			http.Error(w, "success field is required", http.StatusBadRequest)
			return
		}
		//internal event construction
		loginEvent := LoginEvent{
			AccountIdentfier: req.AccountIdentifier,
			IPAddress:        req.IPAddress,
			Success:          *req.Success,
			Timestamp:        time.Now().UTC(),
		}
		_ = loginEvent

		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)

		json.NewEncoder(w).Encode(map[string]string{
			"status":  "validated",
			"message": "Login event passed validation",
		})
	}
}
