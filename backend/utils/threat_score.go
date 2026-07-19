package utils

func CalculateThreatScore(category string) (string, int) {

	switch category {

	case "Ransomware":
		return "High", 9

	case "Data Breach":
		return "High", 8

	case "Hacktivism":
		return "Medium", 6

	case "Malware":
		return "Medium", 5

	case "DDoS":
		return "Low", 4

	default:
		return "Unknown", 1
	}

}
