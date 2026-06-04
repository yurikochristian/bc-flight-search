package repo

import "strings"

func airportCodeToCity(code string) string {
	switch strings.ToUpper(strings.TrimSpace(code)) {
	case "CGK":
		return "Jakarta"
	case "DPS":
		return "Denpasar"
	default:
		return ""
	}
}
