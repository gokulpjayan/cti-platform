package models

type CategoryStat struct {
	Category string `json:"category" bson:"_id"`
	Count    int    `json:"count" bson:"count"`
}
