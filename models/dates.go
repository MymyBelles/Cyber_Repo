package models

import (
	"fmt"
	"strings"
	"time"
)

func FormatFrenchDate(value string) string {
	value = strings.TrimSpace(value)

	if value == "" {
		return "Non renseignée"
	}

	date, err := time.Parse(time.RFC3339, value)

	if err != nil {
		return "Date indisponible"
	}

	months := [...]string{
		"janvier",
		"février",
		"mars",
		"avril",
		"mai",
		"juin",
		"juillet",
		"août",
		"septembre",
		"octobre",
		"novembre",
		"décembre",
	}

	return fmt.Sprintf(
		"%d %s %d",
		date.Day(),
		months[int(date.Month())-1],
		date.Year(),
	)
}

func (r Repository) FormattedCreatedAt() string {
	return FormatFrenchDate(r.CreatedAt)
}

func (r Repository) FormattedUpdatedAt() string {
	return FormatFrenchDate(r.UpdatedAt)
}
