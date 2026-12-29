package services

import (
	"math"
	"reflect"
	"testing"

	"github.com/MymyBelles/Cyber_Repo/models"
)

// Test 1 : vérification des statistiques générales.
func TestCalculateRepositoryStatistics(t *testing.T) {
	repositories := []models.Repository{
		{
			ID:              1,
			Name:            "Project A",
			Language:        "Go",
			StargazersCount: 100,
			ForksCount:      20,
			OpenIssuesCount: 5,
			Archived:        false,
		},
		{
			ID:              2,
			Name:            "Project B",
			Language:        "Python",
			StargazersCount: 200,
			ForksCount:      30,
			OpenIssuesCount: 10,
			Archived:        true,
		},
		{
			ID:              3,
			Name:            "Project C",
			Language:        "Go",
			StargazersCount: 300,
			ForksCount:      50,
			OpenIssuesCount: 15,
			Archived:        false,
		},
	}

	got := CalculateRepositoryStatistics(repositories)

	want := RepositoryStatistics{
		TotalRepositories:       3,
		TotalStars:              600,
		TotalForks:              100,
		TotalOpenIssues:         30,
		NonArchivedRepositories: 2,
		ArchivedRepositories:    1,
		DistinctLanguages:       2,
		AverageStars:            200,
		NonArchivedPercentage:   66.66666666666667,
		ArchivedPercentage:      33.33333333333333,
	}

	// Comparaison des valeurs décimales avec une tolérance.
	if math.Abs(got.NonArchivedPercentage-
		want.NonArchivedPercentage) > 0.000001 {
		t.Errorf("Pourcentage non archivé : obtenu %f, attendu %f",
			got.NonArchivedPercentage,
			want.NonArchivedPercentage)
	}

	if math.Abs(got.ArchivedPercentage-
		want.ArchivedPercentage) > 0.000001 {
		t.Errorf("Pourcentage archivé : obtenu %f, attendu %f",
			got.ArchivedPercentage,
			want.ArchivedPercentage)
	}

	// Neutralisation des pourcentages déjà vérifiés.
	got.NonArchivedPercentage = 0
	got.ArchivedPercentage = 0
	want.NonArchivedPercentage = 0
	want.ArchivedPercentage = 0

	if got != want {
		t.Errorf("Statistiques obtenues : %+v, attendues : %+v",
			got, want)
	}
}

// Test 2 : collection vide.
func TestStatisticsEmptyCollection(t *testing.T) {
	repositories := []models.Repository{}

	got := CalculateRepositoryStatistics(repositories)
	want := RepositoryStatistics{}

	if got != want {
		t.Errorf("Collection vide : obtenu %+v, attendu %+v",
			got, want)
	}
}

// Test 3 : collection nil.
func TestStatisticsNilCollection(t *testing.T) {
	got := CalculateRepositoryStatistics(nil)
	want := RepositoryStatistics{}

	if got != want {
		t.Errorf("Collection nil : obtenu %+v, attendu %+v",
			got, want)
	}
}

// Test 4 : tous les projets sont archivés.
func TestStatisticsAllArchived(t *testing.T) {
	repositories := []models.Repository{
		{ID: 1, Archived: true},
		{ID: 2, Archived: true},
	}

	got := CalculateRepositoryStatistics(repositories)

	if got.ArchivedRepositories != 2 ||
		got.NonArchivedRepositories != 0 ||
		got.ArchivedPercentage != 100 ||
		got.NonArchivedPercentage != 0 {

		t.Errorf("Statistiques incorrectes : %+v", got)
	}
}

// Test 5 : aucun projet n'est archivé.
func TestStatisticsNoneArchived(t *testing.T) {
	repositories := []models.Repository{
		{ID: 1, Archived: false},
		{ID: 2, Archived: false},
	}

	got := CalculateRepositoryStatistics(repositories)

	if got.NonArchivedRepositories != 2 ||
		got.ArchivedRepositories != 0 ||
		got.NonArchivedPercentage != 100 ||
		got.ArchivedPercentage != 0 {

		t.Errorf("Statistiques incorrectes : %+v", got)
	}
}

// Test 6 : langages manquants.
func TestStatisticsMissingLanguages(t *testing.T) {
	repositories := []models.Repository{
		{Language: ""},
		{Language: "   "},
		{Language: "Go"},
	}

	got := CalculateRepositoryStatistics(repositories)

	if got.DistinctLanguages != 1 {
		t.Errorf("Langages distincts : obtenu %d, attendu 1",
			got.DistinctLanguages)
	}
}

// Test 7 : doublons et différences de casse.
func TestStatisticsDuplicateLanguages(t *testing.T) {
	repositories := []models.Repository{
		{Language: "Go"},
		{Language: "go"},
		{Language: " GO "},
		{Language: "Python"},
		{Language: "python"},
		{Language: "Java"},
	}

	got := CalculateRepositoryStatistics(repositories)

	if got.DistinctLanguages != 3 {
		t.Errorf("Langages distincts : obtenu %d, attendu 3",
			got.DistinctLanguages)
	}
}

// Test 8 : moyenne décimale.
func TestStatisticsDecimalAverage(t *testing.T) {
	repositories := []models.Repository{
		{StargazersCount: 10},
		{StargazersCount: 15},
	}

	got := CalculateRepositoryStatistics(repositories)

	if got.AverageStars != 12.5 {
		t.Errorf("Moyenne obtenue : %f, attendue : 12.5",
			got.AverageStars)
	}
}

// Test 9 : préservation de la collection originale.
func TestStatisticsDoesNotModifyRepositories(t *testing.T) {
	repositories := []models.Repository{
		{
			ID:              1,
			Name:            "Project A",
			Language:        " Go ",
			StargazersCount: 100,
			License: &models.License{
				Key:  "mit",
				Name: "MIT License",
			},
		},
		{
			ID:              2,
			Name:            "Project B",
			Language:        "Python",
			StargazersCount: 200,
			Archived:        true,
		},
	}

	original := cloneRepositories(repositories)

	CalculateRepositoryStatistics(repositories)

	if !reflect.DeepEqual(repositories, original) {
		t.Error("La collection originale a été modifiée")
	}
}
