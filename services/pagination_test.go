package services

import (
	"testing"

	"github.com/MymyBelles/Cyber_Repo/models"
)

func TestPaginateRepositories(t *testing.T) {

	repositories := make([]models.Repository, 55)

	for i := range repositories {
		repositories[i].ID = int64(i + 1)
	}

	tests := []struct {
		Name        string
		Page        int
		PerPage     int
		WantPage    int
		WantPerPage int
		WantPages   int
		WantCount   int
		WantStart   int
		WantEnd     int
		WantPrev    bool
		WantNext    bool
	}{
		{
			"Premiere_page",
			1, 10, 1, 10, 6, 10, 1, 10,
			false, true,
		},
		{
			"Deuxieme_page",
			2, 10, 2, 10, 6, 10, 11, 20,
			true, true,
		},
		{
			"Vingt_par_page",
			1, 20, 1, 20, 3, 20, 1, 20,
			false, true,
		},
		{
			"Trente_par_page",
			1, 30, 1, 30, 2, 30, 1, 30,
			false, true,
		},
		{
			"Derniere_page",
			6, 10, 6, 10, 6, 5, 51, 55,
			true, false,
		},
		{
			"Page_zero",
			0, 10, 1, 10, 6, 10, 1, 10,
			false, true,
		},
		{
			"Page_negative",
			-3, 10, 1, 10, 6, 10, 1, 10,
			false, true,
		},
		{
			"Page_trop_grande",
			100, 10, 6, 10, 6, 5, 51, 55,
			true, false,
		},
		{
			"Taille_invalide",
			1, 15, 1, 20, 3, 20, 1, 20,
			false, true,
		},
		{
			"Taille_zero",
			1, 0, 1, 20, 3, 20, 1, 20,
			false, true,
		},
	}

	for _, test := range tests {

		t.Run(test.Name, func(t *testing.T) {

			result := PaginateRepositories(
				repositories,
				test.Page,
				test.PerPage,
			)

			if result.CurrentPage != test.WantPage {
				t.Fatal("Page actuelle incorrecte")
			}

			if result.PerPage != test.WantPerPage {
				t.Fatal("Taille de page incorrecte")
			}

			if result.TotalPages != test.WantPages {
				t.Fatal("Nombre de pages incorrect")
			}

			if result.TotalItems != 55 {
				t.Fatal("Nombre total incorrect")
			}

			if len(result.Repositories) != test.WantCount {
				t.Fatal("Nombre de depots incorrect")
			}

			if result.StartItem != test.WantStart ||
				result.EndItem != test.WantEnd {

				t.Fatal("Limites de pagination incorrectes")
			}

			if result.HasPrevious != test.WantPrev ||
				result.HasNext != test.WantNext {

				t.Fatal("Navigation incorrecte")
			}

			if result.HasPrevious &&
				result.PreviousPage != result.CurrentPage-1 {

				t.Fatal("Page precedente incorrecte")
			}

			if result.HasNext &&
				result.NextPage != result.CurrentPage+1 {

				t.Fatal("Page suivante incorrecte")
			}

			for i, repository := range result.Repositories {

				expectedID := int64(test.WantStart + i)

				if repository.ID != expectedID {
					t.Fatal("Depot incorrect")
				}
			}

			t.Logf(
				"Page %d/%d : %d depots, de %d a %d",
				result.CurrentPage,
				result.TotalPages,
				len(result.Repositories),
				result.StartItem,
				result.EndItem,
			)
		})
	}
}

func TestPaginateEmptyList(t *testing.T) {

	result := PaginateRepositories(
		[]models.Repository{},
		1,
		20,
	)

	if len(result.Repositories) != 0 ||
		result.TotalItems != 0 ||
		result.TotalPages != 0 ||
		result.StartItem != 0 ||
		result.EndItem != 0 ||
		result.HasPrevious ||
		result.HasNext {

		t.Fatal("Pagination vide incorrecte")
	}
}

func TestPaginateExactDivision(t *testing.T) {

	repositories := make([]models.Repository, 40)

	result := PaginateRepositories(
		repositories,
		2,
		20,
	)

	if result.TotalPages != 2 ||
		len(result.Repositories) != 20 ||
		result.HasNext {

		t.Fatal("Division exacte incorrecte")
	}
}

func TestPaginateSinglePage(t *testing.T) {

	repositories := make([]models.Repository, 5)

	result := PaginateRepositories(
		repositories,
		1,
		20,
	)

	if result.TotalPages != 1 ||
		len(result.Repositories) != 5 ||
		result.HasPrevious ||
		result.HasNext {

		t.Fatal("Pagination sur une seule page incorrecte")
	}
}
