package models

type VictimProfile struct {
	Victim         string   `json:"victim"`
	TotalIncidents int      `json:"total_incidents"`
	ThreatActors   []string `json:"threat_actors"`
	Categories     []string `json:"categories"`
	LastSeen       string   `json:"last_seen"`
	HighestScore   int      `json:"highest_score"`
	Severity       string   `json:"severity"`
}
