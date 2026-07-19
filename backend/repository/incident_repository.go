package repository

import (
	"context"

	"cti-platform/config"
	"cti-platform/models"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
)

// Insert a new incident
func InsertIncident(incident models.Incident) error {

	collection := config.DB.Collection("incidents")

	_, err := collection.InsertOne(context.Background(), incident)

	if err != nil {
		return err
	}

	return nil
}

// Get all incidents with filters and pagination
func GetAllIncidents(
	title,
	category,
	country,
	source string,
	page,
	limit int,
) ([]models.Incident, error) {

	collection := config.DB.Collection("incidents")

	filter := bson.M{}

	if title != "" {
		filter["title"] = bson.M{
			"$regex":   title,
			"$options": "i",
		}
	}

	if category != "" {
		filter["category"] = category
	}

	if country != "" {
		filter["country"] = country
	}

	if source != "" {
		filter["source"] = source
	}

	// Pagination
	skip := (page - 1) * limit

	findOptions := options.Find()

	findOptions.SetSkip(int64(skip))
	findOptions.SetLimit(int64(limit))

	cursor, err := collection.Find(
		context.Background(),
		filter,
		findOptions,
	)

	if err != nil {
		return nil, err
	}

	defer cursor.Close(context.Background())

	var incidents []models.Incident

	for cursor.Next(context.Background()) {

		var incident models.Incident

		if err := cursor.Decode(&incident); err != nil {
			return nil, err
		}

		incidents = append(incidents, incident)
	}

	return incidents, nil
}

// Check whether an incident already exists
func IncidentExists(title, victim string) (bool, error) {

	collection := config.DB.Collection("incidents")

	filter := bson.M{
		"title":  title,
		"victim": victim,
	}

	count, err := collection.CountDocuments(
		context.Background(),
		filter,
	)

	if err != nil {
		return false, err
	}

	return count > 0, nil
}

// Dashboard summary
func GetDashboardSummary() (models.DashboardSummary, error) {

	collection := config.DB.Collection("incidents")

	total, _ := collection.CountDocuments(context.Background(), bson.M{})

	high, _ := collection.CountDocuments(
		context.Background(),
		bson.M{"severity": "High"},
	)

	medium, _ := collection.CountDocuments(
		context.Background(),
		bson.M{"severity": "Medium"},
	)

	low, _ := collection.CountDocuments(
		context.Background(),
		bson.M{"severity": "Low"},
	)

	return models.DashboardSummary{
		TotalIncidents: total,
		HighSeverity:   high,
		MediumSeverity: medium,
		LowSeverity:    low,
	}, nil
}

// Generic dashboard statistics
func GetGroupedStats(field string) ([]models.GroupedStat, error) {

	collection := config.DB.Collection("incidents")

	pipeline := []bson.M{
		{
			"$group": bson.M{
				"_id": "$" + field,
				"count": bson.M{
					"$sum": 1,
				},
			},
		},
		{
			"$sort": bson.M{
				"count": -1,
			},
		},
	}

	cursor, err := collection.Aggregate(
		context.Background(),
		pipeline,
	)

	if err != nil {
		return nil, err
	}

	defer cursor.Close(context.Background())

	var stats []models.GroupedStat

	for cursor.Next(context.Background()) {

		var stat models.GroupedStat

		if err := cursor.Decode(&stat); err != nil {
			return nil, err
		}

		stats = append(stats, stat)
	}

	return stats, nil
}
