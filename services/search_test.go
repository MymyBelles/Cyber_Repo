package services

import (
	"testing"

	"github.com/MymyBelles/Cyber_Repo/models"
)

func TestSearchRepositories(t *testing.T) {

	repositories := []models.Repository{
		{
			ID:          1,
			Name:        "SQLMap",
			Description: "Detection des injections",
		},
		{
			ID:          2,
			Name:        "WebScanner",
			Description: "Analyse des injections SQL",
		},
		{
			ID:          3,
			Name:        "EnDe",
			Description: "Encoder and Decoder",
		},
		{
			ID:          4,
			Name:        "Documentation",
			Description: "",
		},
	}

	tests := []struct {
		Name     string
		Query    string
		Expected []int64
	}{
		{
			"Recherche_par_nom",
			"SQLMap",
			[]int64{1},
		},
		{
			"Recherche_par_description",
			"Encoder",
			[]int64{3},
		},
		{
			"Recherche_sur_deux_proprietes",
			"SQL",
			[]int64{1, 2},
		},
		{
			"Recherche_insensible_a_la_casse",
			"sQl",
			[]int64{1, 2},
		},
		{
			"Recherche_avec_espaces",
			"  SQL  ",
			[]int64{1, 2},
		},
		{
			"Recherche_partielle",
			"Scanner",
			[]int64{2},
		},
		{
			"Recherche_vide",
			"",
			[]int64{1, 2, 3, 4},
		},
		{
			"Aucun_resultat",
			"inexistant",
			[]int64{},
		},
		{
			"Description_manquante",
			"Documentation",
			[]int64{4},
		},
	}

	for _, test := range tests {

		t.Run(test.Name, func(t *testing.T) {

			results := SearchRepositories(
				repositories,
				test.Query,
			)

			if len(results) != len(test.Expected) {
				t.Fatalf(
					"Nombre de résultats incorrect : obtenu %d, attendu %d",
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
				"Recherche %q : %d résultat(s) correct(s)",
				test.Query,
				len(results),
			)
		})
	}
}

func TestSearchRepositoriesEmptyList(t *testing.T) {

	results := SearchRepositories(
		[]models.Repository{},
		"SQL",
	)

	if len(results) != 0 {
		t.Fatal("La liste des résultats devrait être vide")
	}
}
