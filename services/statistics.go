package services

import (
	"strings"

	"github.com/MymyBelles/Cyber_Repo/models"
)

// RepositoryStatistics contient les statistiques
// générales de la collection de projets.
type RepositoryStatistics struct {
	TotalRepositories       int
	TotalStars              int64
	TotalForks              int64
	TotalOpenIssues         int64
	NonArchivedRepositories int
	ArchivedRepositories    int
	DistinctLanguages       int
	AverageStars            float64
	NonArchivedPercentage   float64
	ArchivedPercentage      float64
}

// CalculateRepositoryStatistics calcule les statistiques
// sans modifier la collection originale.
func CalculateRepositoryStatistics(
	repositories []models.Repository,
) RepositoryStatistics {

	statistics := RepositoryStatistics{
		TotalRepositories: len(repositories),
	}

	// Ensemble des langages principaux distincts.
	languages := make(map[string]bool)

	// Parcours de tous les projets.
	for _, repository := range repositories {

		statistics.TotalStars += int64(repository.StargazersCount)
		statistics.TotalForks += int64(repository.ForksCount)
		statistics.TotalOpenIssues += int64(repository.OpenIssuesCount)

		// Comptage des projets archivés et non archivés.
		if repository.Archived {
			statistics.ArchivedRepositories++
		} else {
			statistics.NonArchivedRepositories++
		}

		// Enregistrement des langages renseignés.
		language := strings.ToLower(
			strings.TrimSpace(repository.Language),
		)

		if language != "" {
			languages[language] = true
		}
	}

	// Nombre de langages principaux différents.
	statistics.DistinctLanguages = len(languages)

	// Protection contre la division par zéro.
	if statistics.TotalRepositories > 0 {

		total := float64(statistics.TotalRepositories)

		statistics.AverageStars =
			float64(statistics.TotalStars) / total

		statistics.NonArchivedPercentage =
			float64(statistics.NonArchivedRepositories) / total * 100

		statistics.ArchivedPercentage =
			float64(statistics.ArchivedRepositories) / total * 100
	}

	return statistics
}
