package models

type DashboardSummary struct {
	TotalIncidents int64 `json:"total_incidents"`
	HighSeverity   int64 `json:"high_severity"`
	MediumSeverity int64 `json:"medium_severity"`
	LowSeverity    int64 `json:"low_severity"`
}
