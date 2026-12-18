package services

import (
	"testing"

	"github.com/MymyBelles/Cyber_Repo/models"
)

func TestFilterRepositories(t *testing.T) {

	repositories := []models.Repository{
		{
			ID:              1,
			Name:            "EnDe",
			Language:        "JavaScript",
			StargazersCount: 41,
			Archived:        false,
		},
		{
			ID:              2,
			Name:            "WebScarab",
			Language:        "Java",
			StargazersCount: 614,
			Archived:        true,
		},
		{
			ID:              3,
			Name:            "Scanner",
			Language:        "Java",
			StargazersCount: 150,
			Archived:        false,
		},
		{
			ID:              4,
			Name:            "SecurityTool",
			Language:        "Python",
			StargazersCount: 300,
			Archived:        false,
		},
		{
			ID:              5,
			Name:            "Documentation",
			Language:        "",
			StargazersCount: 0,
			Archived:        false,
		},
	}

	tests := []struct {
		Name     string
		Filters  RepositoryFilters
		Expected []int64
	}{
		{
			"Aucun_filtre",
			RepositoryFilters{},
			[]int64{1, 2, 3, 4, 5},
		},
		{
			"Filtre_langage",
			RepositoryFilters{Language: "Java"},
			[]int64{2, 3},
		},
		{
			"Langage_insensible_a_la_casse",
			RepositoryFilters{Language: "java"},
			[]int64{2, 3},
		},
		{
			"Filtre_etoiles",
			RepositoryFilters{MinStars: 100},
			[]int64{2, 3, 4},
		},
		{
			"Minimum_etoiles_inclus",
			RepositoryFilters{MinStars: 150},
			[]int64{2, 3, 4},
		},
		{
			"Projets_archives",
			RepositoryFilters{Status: "archived"},
			[]int64{2},
		},
		{
			"Projets_non_archives",
			RepositoryFilters{Status: "active"},
			[]int64{1, 3, 4, 5},
		},
		{
			"Deux_filtres_cumules",
			RepositoryFilters{
				Language: "Java",
				MinStars: 200,
			},
			[]int64{2},
		},
		{
			"Trois_filtres_cumules",
			RepositoryFilters{
				Language: "Java",
				MinStars: 100,
				Status:   "active",
			},
			[]int64{3},
		},
		{
			"Aucun_resultat",
			RepositoryFilters{
				Language: "Java",
				MinStars: 500,
				Status:   "active",
			},
			[]int64{},
		},
		{
			"Langage_inexistant",
			RepositoryFilters{Language: "Inexistant"},
			[]int64{},
		},
	}

	for _, test := range tests {

		t.Run(test.Name, func(t *testing.T) {

			results := FilterRepositories(
				repositories,
				test.Filters,
			)

			if len(results) != len(test.Expected) {
				t.Fatalf(
					"Nombre incorrect : obtenu %d, attendu %d",
					len(results),
					len(test.Expected),
				)
			}

			for i, expectedID := range test.Expected {

				if results[i].ID != expectedID {
					t.Fatalf(
						"ID incorrect : obtenu %d, attendu %d",
						results[i].ID,
						expectedID,
					)
				}
			}

			t.Logf(
				"%d resultat(s) correct(s)",
				len(results),
			)
		})
	}
}

func TestFilterRepositoriesEmptyList(t *testing.T) {

	results := FilterRepositories(
		[]models.Repository{},
		RepositoryFilters{Language: "Go"},
	)

	if len(results) != 0 {
		t.Fatal("La liste devrait etre vide")
	}
}
