package services

import (
	"errors"

	"cti-platform/models"
	"cti-platform/repository"
	"cti-platform/utils"
)

// Allowed fields for dashboard grouping
var allowedDashboardFields = map[string]bool{
	"category":     true,
	"country":      true,
	"industry":     true,
	"source":       true,
	"threat_actor": true,
}

// =======================
// Incident Services
// =======================

// Get all incidents with filters and pagination
func GetIncidents(
	title,
	category,
	country,
	source string,
	page,
	limit int,
) ([]models.Incident, error) {

	return repository.GetAllIncidents(
		title,
		category,
		country,
		source,
		page,
		limit,
	)
}

// Create a new incident
func CreateIncident(incident models.Incident) error {

	// Check for duplicates
	exists, err := repository.IncidentExists(
		incident.Title,
		incident.Victim,
	)

	if err != nil {
		return err
	}

	if exists {
		return errors.New("incident already exists")
	}

	// Calculate threat score
	severity, score := utils.CalculateThreatScore(
		incident.Category,
	)

	incident.Severity = severity
	incident.Score = score

	// Save incident
	return repository.InsertIncident(incident)
}

// =======================
// Dashboard Services
// =======================

// Dashboard summary
func GetDashboardSummary() (models.DashboardSummary, error) {
	return repository.GetDashboardSummary()
}

// Generic grouped statistics
func GetGroupedStats(field string) ([]models.GroupedStat, error) {

	if !allowedDashboardFields[field] {
		return nil, errors.New("invalid dashboard field")
	}

	return repository.GetGroupedStats(field)
}
