package services

import (
	"github.com/MymyBelles/Cyber_Repo/models"
)

type PaginationResult struct {
	Repositories []models.Repository
	CurrentPage  int
	PerPage      int
	TotalItems   int
	TotalPages   int
	StartItem    int
	EndItem      int
	HasPrevious  bool
	HasNext      bool
	PreviousPage int
	NextPage     int
}

func PaginateRepositories(
	repositories []models.Repository,
	page int,
	perPage int,
) PaginationResult {

	if perPage != 10 &&
		perPage != 20 &&
		perPage != 30 {

		perPage = 20
	}

	totalItems := len(repositories)

	totalPages := totalItems / perPage

	if totalItems%perPage != 0 {
		totalPages++
	}

	if totalPages == 0 {

		return PaginationResult{
			Repositories: []models.Repository{},
			CurrentPage:  1,
			PerPage:      perPage,
			TotalItems:   0,
			TotalPages:   0,
		}
	}

	if page < 1 {
		page = 1
	}

	if page > totalPages {
		page = totalPages
	}

	start := (page - 1) * perPage
	end := start + perPage

	if end > totalItems {
		end = totalItems
	}

	result := PaginationResult{
		Repositories: repositories[start:end],
		CurrentPage:  page,
		PerPage:      perPage,
		TotalItems:   totalItems,
		TotalPages:   totalPages,
		StartItem:    start + 1,
		EndItem:      end,
		HasPrevious:  page > 1,
		HasNext:      page < totalPages,
	}

	if result.HasPrevious {
		result.PreviousPage = page - 1
	}

	if result.HasNext {
		result.NextPage = page + 1
	}

	return result
}
