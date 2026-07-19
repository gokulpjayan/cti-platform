package models

type ThreatActorStat struct {
	ThreatActor string `json:"threat_actor" bson:"_id"`
	Count       int    `json:"count" bson:"count"`
}
