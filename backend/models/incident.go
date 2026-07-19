package models

type Incident struct {
	Title       string   `json:"title" bson:"title" binding:"required"`
	Source      string   `json:"source" bson:"source" binding:"required"`
	Category    string   `json:"category" bson:"category" binding:"required"`
	ThreatActor string   `json:"threat_actor" bson:"threat_actor"`
	Victim      string   `json:"victim" bson:"victim"`
	Country     string   `json:"country" bson:"country"`
	Industry    string   `json:"industry" bson:"industry"`
	Description string   `json:"description" bson:"description"`
	URL         string   `json:"url" bson:"url"`
	Date        string   `json:"date" bson:"date"`
	Tags        []string `json:"tags" bson:"tags"`
	Severity    string   `json:"severity" bson:"severity"`
	Score       int      `json:"score" bson:"score"`
}
