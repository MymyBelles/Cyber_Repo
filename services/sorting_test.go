package services

import (
	"reflect"
	"testing"

	"github.com/MymyBelles/Cyber_Repo/models"
)

// Collection fictive utilisée pour les tests.
func sortingTestRepositories() []models.Repository {

	return []models.Repository{
		{
			ID:              1,
			Name:            "ZAP",
			StargazersCount: 100,
			CreatedAt:       "2020-01-01T10:00:00Z",
			UpdatedAt:       "2026-03-01T10:00:00Z",
		},
		{
			ID:              2,
			Name:            "amass",
			StargazersCount: 300,
			CreatedAt:       "2022-01-01T10:00:00Z",
			UpdatedAt:       "2026-01-01T10:00:00Z",
		},
		{
			ID:              3,
			Name:            "WebScarab",
			StargazersCount: 50,
			CreatedAt:       "2018-01-01T10:00:00Z",
			UpdatedAt:       "2026-02-01T10:00:00Z",
		},
	}
}

// Extraire les identifiants pour comparer l'ordre des résultats.
func sortingRepositoryIDs(
	repositories []models.Repository,
) []int64 {

	ids := make([]int64, 0, len(repositories))

	for _, repository := range repositories {
		ids = append(ids, repository.ID)
	}

	return ids
}

// Vérifier les sept modes de tri et les modes invalides.
func TestSortRepositories(t *testing.T) {

	tests := []struct {
		name     string
		mode     string
		expected []int64
	}{
		{
			"Ordre par défaut",
			SortDefault,
			[]int64{1, 2, 3},
		},
		{
			"Popularité décroissante",
			SortStarsDesc,
			[]int64{2, 1, 3},
		},
		{
			"Popularité croissante",
			SortStarsAsc,
			[]int64{3, 1, 2},
		},
		{
			"Nom A-Z",
			SortNameAsc,
			[]int64{2, 3, 1},
		},
		{
			"Nom Z-A",
			SortNameDesc,
			[]int64{1, 3, 2},
		},
		{
			"Création récente",
			SortCreatedDesc,
			[]int64{2, 1, 3},
		},
		{
			"Mise à jour récente",
			SortUpdatedDesc,
			[]int64{1, 3, 2},
		},
		{
			"Mode invalide",
			"unknown",
			[]int64{1, 2, 3},
		},
		{
			"Mode vide",
			"",
			[]int64{1, 2, 3},
		},
	}

	for _, test := range tests {

		t.Run(test.name, func(t *testing.T) {

			repositories := sortingTestRepositories()

			results := SortRepositories(
				repositories,
				test.mode,
			)

			actual := sortingRepositoryIDs(results)

			if !reflect.DeepEqual(actual, test.expected) {
				t.Errorf(
					"Résultat obtenu : %v, attendu : %v",
					actual,
					test.expected,
				)
			}
		})
	}
}

// Vérifier que la collection originale reste intacte.
func TestSortRepositoriesPreservesOriginal(t *testing.T) {

	repositories := sortingTestRepositories()
	expected := sortingTestRepositories()

	results := SortRepositories(
		repositories,
		SortStarsDesc,
	)

	if !reflect.DeepEqual(repositories, expected) {
		t.Fatal("La collection originale a été modifiée")
	}

	results[0].Name = "Modified"

	if !reflect.DeepEqual(repositories, expected) {
		t.Fatal("Le résultat partage la collection originale")
	}
}

// Vérifier le comportement avec une collection vide.
func TestSortRepositoriesEmpty(t *testing.T) {

	results := SortRepositories(
		[]models.Repository{},
		SortStarsDesc,
	)

	if len(results) != 0 {
		t.Error("La collection devrait être vide")
	}
}

// Vérifier le comportement avec un seul projet.
func TestSortRepositoriesSingle(t *testing.T) {

	repositories := []models.Repository{
		{ID: 1, Name: "ZAP"},
	}

	results := SortRepositories(
		repositories,
		SortNameAsc,
	)

	if !reflect.DeepEqual(results, repositories) {
		t.Error("Le projet unique ne devrait pas changer")
	}
}

// Vérifier la stabilité du tri en cas d'égalité.
func TestSortRepositoriesStable(t *testing.T) {

	repositories := []models.Repository{
		{ID: 1, StargazersCount: 100},
		{ID: 2, StargazersCount: 100},
		{ID: 3, StargazersCount: 300},
	}

	results := SortRepositories(
		repositories,
		SortStarsDesc,
	)

	expected := []int64{3, 1, 2}

	if !reflect.DeepEqual(
		sortingRepositoryIDs(results),
		expected,
	) {
		t.Error("L'ordre des projets équivalents a changé")
	}
}

// Vérifier les dates invalides et manquantes.
func TestSortRepositoriesInvalidDates(t *testing.T) {

	repositories := []models.Repository{
		{ID: 1, CreatedAt: "invalid"},
		{ID: 2, CreatedAt: "2025-01-01T10:00:00Z"},
		{ID: 3, CreatedAt: ""},
		{ID: 4, CreatedAt: "2026-01-01T10:00:00Z"},
	}

	results := SortRepositories(
		repositories,
		SortCreatedDesc,
	)

	expected := []int64{4, 2, 1, 3}

	if !reflect.DeepEqual(
		sortingRepositoryIDs(results),
		expected,
	) {
		t.Error("Les dates invalides doivent être placées à la fin")
	}
}

// Vérifier la comparaison des fuseaux horaires.
func TestSortRepositoriesTimeZones(t *testing.T) {

	repositories := []models.Repository{
		{ID: 1, UpdatedAt: "2026-01-01T12:00:00+02:00"},
		{ID: 2, UpdatedAt: "2026-01-01T11:00:00Z"},
	}

	results := SortRepositories(
		repositories,
		SortUpdatedDesc,
	)

	expected := []int64{2, 1}

	if !reflect.DeepEqual(
		sortingRepositoryIDs(results),
		expected,
	) {
		t.Error("Les fuseaux horaires sont mal comparés")
	}
}
