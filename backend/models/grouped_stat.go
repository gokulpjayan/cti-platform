package models

type GroupedStat struct {
	Name  string `json:"name" bson:"_id"`
	Count int    `json:"count" bson:"count"`
}
