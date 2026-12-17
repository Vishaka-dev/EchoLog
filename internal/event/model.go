package event

import "time"

type LoginEvent struct {
	AccountIdentfier string    `json:"account_identifier"`
	IPAddress        string    `json:"ip_address"`
	Success          bool      `json:"success"`
	Timestamp        time.Time `json:"timestamp"`
}
