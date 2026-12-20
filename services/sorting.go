package services

import (
	"sort"
	"strings"
	"time"

	"github.com/MymyBelles/Cyber_Repo/models"
)

// Modes de tri disponibles.
const (
	SortDefault     = "default"
	SortStarsDesc   = "stars_desc"
	SortStarsAsc    = "stars_asc"
	SortNameAsc     = "name_asc"
	SortNameDesc    = "name_desc"
	SortCreatedDesc = "created_desc"
	SortUpdatedDesc = "updated_desc"
)

// NormalizeSortMode vérifie que le mode de tri est autorisé.
func NormalizeSortMode(mode string) string {

	switch mode {

	case SortDefault,
		SortStarsDesc,
		SortStarsAsc,
		SortNameAsc,
		SortNameDesc,
		SortCreatedDesc,
		SortUpdatedDesc:

		return mode

	default:
		return SortDefault
	}
}

// SortRepositories trie une copie de la collection.
func SortRepositories(
	repositories []models.Repository,
	mode string,
) []models.Repository {

	mode = NormalizeSortMode(mode)

	// Copier la collection pour préserver les données originales.
	results := make([]models.Repository, len(repositories))

	copy(results, repositories)

	switch mode {

	case SortStarsDesc:

		sort.SliceStable(results, func(i, j int) bool {
			return results[i].StargazersCount >
				results[j].StargazersCount
		})

	case SortStarsAsc:

		sort.SliceStable(results, func(i, j int) bool {
			return results[i].StargazersCount <
				results[j].StargazersCount
		})

	case SortNameAsc:

		sort.SliceStable(results, func(i, j int) bool {
			return strings.ToLower(results[i].Name) <
				strings.ToLower(results[j].Name)
		})

	case SortNameDesc:

		sort.SliceStable(results, func(i, j int) bool {
			return strings.ToLower(results[i].Name) >
				strings.ToLower(results[j].Name)
		})

	case SortCreatedDesc:

		sort.SliceStable(results, func(i, j int) bool {
			return isMoreRecent(
				results[i].CreatedAt,
				results[j].CreatedAt,
			)
		})

	case SortUpdatedDesc:

		sort.SliceStable(results, func(i, j int) bool {
			return isMoreRecent(
				results[i].UpdatedAt,
				results[j].UpdatedAt,
			)
		})
	}

	return results
}

// isMoreRecent compare deux dates au format RFC3339.
// Les dates invalides sont placées après les dates valides.
func isMoreRecent(first string, second string) bool {

	firstDate, firstErr := time.Parse(time.RFC3339, first)
	secondDate, secondErr := time.Parse(time.RFC3339, second)

	if firstErr != nil {
		return false
	}

	if secondErr != nil {
		return true
	}

	return firstDate.After(secondDate)
}
