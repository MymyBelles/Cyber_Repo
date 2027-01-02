package services

import "github.com/MymyBelles/Cyber_Repo/models"

// RankedRepository représente un projet et son rang
// dans le classement des projets populaires.
type RankedRepository struct {
	Rank int
	models.Repository
}

// GetTopRepositories retourne les dix projets
// possédant le plus d'étoiles sur GitHub.
func GetTopRepositories(
	repositories []models.Repository,
) []RankedRepository {

	const maxRepositories = 10

	// Réutilisation du service de tri FT5.
	sorted := SortRepositories(
		repositories,
		SortStarsDesc,
	)

	// Limitation du classement à dix projets.
	if len(sorted) > maxRepositories {
		sorted = sorted[:maxRepositories]
	}

	// Construction du classement.
	results := make(
		[]RankedRepository,
		0,
		len(sorted),
	)

	for index, repository := range sorted {

		results = append(
			results,
			RankedRepository{
				Rank:       index + 1,
				Repository: repository,
			},
		)
	}

	return results
}
