package services

import (
	"sort"
	"strings"

	"github.com/MymyBelles/Cyber_Repo/models"
)

// LanguageStatistic représente les statistiques
// d'un langage principal.
type LanguageStatistic struct {
	Language   string
	Count      int
	Percentage float64
}

// LanguageStatistics contient la répartition
// des langages de la collection.
type LanguageStatistics struct {
	Languages         []LanguageStatistic
	TotalRepositories int
	KnownLanguages    int
	UnknownLanguages  int
	UnknownPercentage float64
	OtherLanguages    int
	OtherPercentage   float64
	DistinctLanguages int
}

// CalculateLanguageStatistics calcule les dix langages
// principaux les plus représentés dans la collection.
func CalculateLanguageStatistics(
	repositories []models.Repository,
) LanguageStatistics {

	statistics := LanguageStatistics{
		TotalRepositories: len(repositories),
		Languages:         make([]LanguageStatistic, 0),
	}

	// Protection contre une collection vide.
	if statistics.TotalRepositories == 0 {
		return statistics
	}

	// Comptage des langages sans distinction de casse.
	counts := make(map[string]int)

	// Conservation du nom original des langages.
	names := make(map[string]string)

	for _, repository := range repositories {

		language := strings.TrimSpace(repository.Language)

		// Comptage des langages non renseignés.
		if language == "" {
			statistics.UnknownLanguages++
			continue
		}

		key := strings.ToLower(language)

		counts[key]++

		if _, exists := names[key]; !exists {
			names[key] = language
		}

		statistics.KnownLanguages++
	}

	statistics.DistinctLanguages = len(counts)

	total := float64(statistics.TotalRepositories)

	// Calcul du pourcentage de projets sans langage.
	statistics.UnknownPercentage =
		float64(statistics.UnknownLanguages) / total * 100

	// Transformation des résultats en liste.
	for key, count := range counts {

		statistics.Languages = append(
			statistics.Languages,
			LanguageStatistic{
				Language:   names[key],
				Count:      count,
				Percentage: float64(count) / total * 100,
			},
		)
	}

	// Tri décroissant par nombre de projets.
	// En cas d'égalité, tri alphabétique.
	sort.Slice(statistics.Languages, func(i, j int) bool {

		first := statistics.Languages[i]
		second := statistics.Languages[j]

		if first.Count == second.Count {
			return strings.ToLower(first.Language) <
				strings.ToLower(second.Language)
		}

		return first.Count > second.Count
	})

	// Conservation des dix premiers langages.
	const maxLanguages = 10

	if len(statistics.Languages) > maxLanguages {

		for _, language := range statistics.Languages[maxLanguages:] {
			statistics.OtherLanguages += language.Count
		}

		statistics.OtherPercentage =
			float64(statistics.OtherLanguages) / total * 100

		statistics.Languages =
			statistics.Languages[:maxLanguages]
	}

	return statistics
}
