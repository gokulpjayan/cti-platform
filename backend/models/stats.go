package models

type Stats struct {
	TotalIncidents int64 `json:"total_incidents"`
	Ransomware     int64 `json:"ransomware"`
	Hacktivism     int64 `json:"hacktivism"`
	DDoS           int64 `json:"ddos"`
}
