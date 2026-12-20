package models

import "testing"

func TestFormatFrenchDate(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		expected string
	}{
		{"Janvier", "2024-01-15T10:30:00Z", "15 janvier 2024"},
		{"Fevrier", "2024-02-29T12:00:00Z", "29 février 2024"},
		{"Mars", "2024-03-10T12:00:00Z", "10 mars 2024"},
		{"Avril", "2024-04-12T12:00:00Z", "12 avril 2024"},
		{"Mai", "2024-05-01T12:00:00Z", "1 mai 2024"},
		{"Juin", "2024-06-18T12:00:00Z", "18 juin 2024"},
		{"Juillet", "2024-07-14T12:00:00Z", "14 juillet 2024"},
		{"Aout", "2024-08-03T12:00:00Z", "3 août 2024"},
		{"Septembre", "2024-09-10T12:00:00Z", "10 septembre 2024"},
		{"Octobre", "2024-10-15T12:00:00Z", "15 octobre 2024"},
		{"Novembre", "2024-11-20T12:00:00Z", "20 novembre 2024"},
		{"Decembre", "2026-12-20T08:00:00Z", "20 décembre 2026"},
		{"Date vide", "", "Non renseignée"},
		{"Espaces seuls", "   ", "Non renseignée"},
		{"Date invalide", "incorrect", "Date indisponible"},
		{"Date impossible", "2025-02-29T12:00:00Z", "Date indisponible"},
		{"Espaces autour", " 2024-06-18T12:00:00Z ", "18 juin 2024"},
		{"Fuseau horaire", "2024-06-18T00:30:00+02:00", "18 juin 2024"},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			result := FormatFrenchDate(test.input)

			if result != test.expected {
				t.Errorf(
					"FormatFrenchDate(%q) = %q ; attendu : %q",
					test.input,
					result,
					test.expected,
				)
			}
		})
	}
}

func TestFormattedCreatedAt(t *testing.T) {
	repository := Repository{
		CreatedAt: "2024-06-18T12:00:00Z",
	}

	expected := "18 juin 2024"
	result := repository.FormattedCreatedAt()

	if result != expected {
		t.Errorf("Résultat : %q ; attendu : %q", result, expected)
	}
}

func TestFormattedUpdatedAt(t *testing.T) {
	repository := Repository{
		UpdatedAt: "2026-12-20T08:00:00Z",
	}

	expected := "20 décembre 2026"
	result := repository.FormattedUpdatedAt()

	if result != expected {
		t.Errorf("Résultat : %q ; attendu : %q", result, expected)
	}
}
