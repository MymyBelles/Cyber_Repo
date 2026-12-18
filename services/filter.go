package services

import (
	"strings"

	"github.com/MymyBelles/Cyber_Repo/models"
)

type RepositoryFilters struct {
	Language string
	MinStars int
	Status   string
}

func FilterRepositories(
	repositories []models.Repository,
	filters RepositoryFilters,
) []models.Repository {

	results := make([]models.Repository, 0)

	language := strings.TrimSpace(filters.Language)

	for _, repository := range repositories {

		if language != "" &&
			!strings.EqualFold(repository.Language, language) {

			continue
		}

		if repository.StargazersCount < filters.MinStars {
			continue
		}

		if filters.Status == "active" && repository.Archived {
			continue
		}

		if filters.Status == "archived" && !repository.Archived {
			continue
		}

		results = append(results, repository)
	}

	return results
}
