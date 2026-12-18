package services

import (
	"strings"

	"github.com/MymyBelles/Cyber_Repo/models"
)

func SearchRepositories(
	repositories []models.Repository,
	query string,
) []models.Repository {

	query = strings.ToLower(strings.TrimSpace(query))

	results := make([]models.Repository, 0)

	for _, repository := range repositories {

		name := strings.ToLower(repository.Name)
		description := strings.ToLower(repository.Description)

		if strings.Contains(name, query) ||
			strings.Contains(description, query) {

			results = append(results, repository)
		}
	}

	return results
}
