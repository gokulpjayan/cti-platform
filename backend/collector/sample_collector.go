package collectors

import "cti-platform/models"

func CollectSampleIncidents() []models.Incident {

	return []models.Incident{

		{
			Title:       "LockBit attacks ABC Manufacturing",
			Source:      "Telegram",
			Category:    "Ransomware",
			ThreatActor: "LockBit",
			Victim:      "ABC Manufacturing",
			Country:     "Germany",
			Industry:    "Manufacturing",
			Description: "Victim listed on ransomware leak site.",
			URL:         "https://example.com/1",
			Date:        "2026-07-15",
			Tags:        []string{"lockbit", "ransomware"},
		},

		{
			Title:       "Medusa targets XYZ Healthcare",
			Source:      "Forum",
			Category:    "Ransomware",
			ThreatActor: "Medusa",
			Victim:      "XYZ Healthcare",
			Country:     "USA",
			Industry:    "Healthcare",
			Description: "Healthcare organization allegedly compromised.",
			URL:         "https://example.com/2",
			Date:        "2026-07-15",
			Tags:        []string{"medusa"},
		},
	}
}
