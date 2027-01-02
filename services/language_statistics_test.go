package services

import (
	"math"
	"reflect"
	"testing"

	"github.com/MymyBelles/Cyber_Repo/models"
)

// Vérifie un pourcentage avec une marge
// adaptée aux nombres décimaux.
func assertLanguagePercentage(
	t *testing.T,
	got float64,
	want float64,
) {
	t.Helper()

	if math.IsNaN(got) || math.Abs(got-want) > 0.000001 {
		t.Errorf("Pourcentage obtenu : %f ; attendu : %f", got, want)
	}
}

// Test 1 : calcul général des statistiques.
func TestLanguageStatisticsBasic(t *testing.T) {

	repositories := []models.Repository{
		{Language: "Go"},
		{Language: "Python"},
		{Language: "Go"},
		{Language: "Java"},
		{Language: "Go"},
	}

	got := CalculateLanguageStatistics(repositories)

	if got.TotalRepositories != 5 {
		t.Errorf("Total attendu : 5 ; obtenu : %d", got.TotalRepositories)
	}

	if got.KnownLanguages != 5 {
		t.Errorf("Projets renseignés attendus : 5 ; obtenu : %d", got.KnownLanguages)
	}

	if got.DistinctLanguages != 3 {
		t.Errorf("Langages distincts attendus : 3 ; obtenu : %d", got.DistinctLanguages)
	}

	want := []LanguageStatistic{
		{Language: "Go", Count: 3, Percentage: 60},
		{Language: "Java", Count: 1, Percentage: 20},
		{Language: "Python", Count: 1, Percentage: 20},
	}

	if !reflect.DeepEqual(got.Languages, want) {
		t.Errorf("Résultat obtenu : %+v ; attendu : %+v", got.Languages, want)
	}
}

// Test 2 : collection vide.
func TestLanguageStatisticsEmpty(t *testing.T) {

	got := CalculateLanguageStatistics([]models.Repository{})

	if got.TotalRepositories != 0 ||
		got.DistinctLanguages != 0 ||
		len(got.Languages) != 0 {

		t.Errorf("Statistiques vides attendues : %+v", got)
	}

	assertLanguagePercentage(t, got.UnknownPercentage, 0)
	assertLanguagePercentage(t, got.OtherPercentage, 0)
}

// Test 3 : collection nil.
func TestLanguageStatisticsNil(t *testing.T) {

	got := CalculateLanguageStatistics(nil)

	if got.TotalRepositories != 0 ||
		len(got.Languages) != 0 {

		t.Errorf("Collection vide attendue : %+v", got)
	}
}

// Test 4 : langages non renseignés.
func TestLanguageStatisticsUnknown(t *testing.T) {

	repositories := []models.Repository{
		{Language: "Go"},
		{Language: ""},
		{Language: "   "},
		{Language: "Python"},
	}

	got := CalculateLanguageStatistics(repositories)

	if got.UnknownLanguages != 2 {
		t.Errorf("Projets non renseignés attendus : 2 ; obtenu : %d", got.UnknownLanguages)
	}

	if got.KnownLanguages != 2 {
		t.Errorf("Projets renseignés attendus : 2 ; obtenu : %d", got.KnownLanguages)
	}

	assertLanguagePercentage(t, got.UnknownPercentage, 50)
}

// Test 5 : tous les langages sont inconnus.
func TestLanguageStatisticsAllUnknown(t *testing.T) {

	repositories := []models.Repository{
		{Language: ""},
		{Language: " "},
		{Language: ""},
	}

	got := CalculateLanguageStatistics(repositories)

	if got.UnknownLanguages != 3 ||
		got.KnownLanguages != 0 ||
		got.DistinctLanguages != 0 ||
		len(got.Languages) != 0 {

		t.Errorf("Résultat inattendu : %+v", got)
	}

	assertLanguagePercentage(t, got.UnknownPercentage, 100)
}

// Test 6 : normalisation de la casse et des espaces.
func TestLanguageStatisticsNormalization(t *testing.T) {

	repositories := []models.Repository{
		{Language: "Go"},
		{Language: "go"},
		{Language: " GO "},
		{Language: "Python"},
		{Language: "python"},
	}

	got := CalculateLanguageStatistics(repositories)

	want := []LanguageStatistic{
		{Language: "Go", Count: 3, Percentage: 60},
		{Language: "Python", Count: 2, Percentage: 40},
	}

	if got.DistinctLanguages != 2 {
		t.Errorf("Deux langages distincts attendus : %+v", got)
	}

	if !reflect.DeepEqual(got.Languages, want) {
		t.Errorf("Normalisation incorrecte : %+v", got.Languages)
	}
}

// Test 7 : tri décroissant par nombre de projets.
func TestLanguageStatisticsDescendingOrder(t *testing.T) {

	repositories := []models.Repository{
		{Language: "Java"},
		{Language: "Python"},
		{Language: "Go"},
		{Language: "Python"},
		{Language: "Go"},
		{Language: "Go"},
	}

	got := CalculateLanguageStatistics(repositories)

	if len(got.Languages) != 3 {
		t.Fatalf("Trois langages attendus : %+v", got)
	}

	if got.Languages[0].Language != "Go" ||
		got.Languages[1].Language != "Python" ||
		got.Languages[2].Language != "Java" {

		t.Errorf("Ordre incorrect : %+v", got.Languages)
	}
}

// Test 8 : tri alphabétique en cas d'égalité.
func TestLanguageStatisticsAlphabeticalOrder(t *testing.T) {

	repositories := []models.Repository{
		{Language: "Python"},
		{Language: "Java"},
		{Language: "Go"},
	}

	got := CalculateLanguageStatistics(repositories)

	if len(got.Languages) != 3 {
		t.Fatalf("Trois langages attendus : %+v", got)
	}

	if got.Languages[0].Language != "Go" ||
		got.Languages[1].Language != "Java" ||
		got.Languages[2].Language != "Python" {

		t.Errorf("Tri alphabétique incorrect : %+v", got.Languages)
	}
}

// Test 9 : limitation aux dix premiers langages.
func TestLanguageStatisticsTopTen(t *testing.T) {

	repositories := []models.Repository{
		{Language: "Go"},
		{Language: "Python"},
		{Language: "Java"},
		{Language: "JavaScript"},
		{Language: "TypeScript"},
		{Language: "HTML"},
		{Language: "CSS"},
		{Language: "Ruby"},
		{Language: "PHP"},
		{Language: "Rust"},
		{Language: "Shell"},
		{Language: "C"},
	}

	got := CalculateLanguageStatistics(repositories)

	if len(got.Languages) != 10 {
		t.Errorf("Dix langages attendus ; obtenu : %d", len(got.Languages))
	}

	if got.DistinctLanguages != 12 {
		t.Errorf("Douze langages distincts attendus ; obtenu : %d", got.DistinctLanguages)
	}

	if got.OtherLanguages != 2 {
		t.Errorf("Deux projets dans Autres attendus ; obtenu : %d", got.OtherLanguages)
	}

	assertLanguagePercentage(t, got.OtherPercentage, 2.0/12.0*100)
}

// Test 10 : cohérence de la somme des pourcentages.
func TestLanguageStatisticsPercentageTotal(t *testing.T) {

	repositories := []models.Repository{
		{Language: "Go"},
		{Language: "Go"},
		{Language: "Python"},
		{Language: "Java"},
		{Language: "JavaScript"},
		{Language: "TypeScript"},
		{Language: "HTML"},
		{Language: "CSS"},
		{Language: "Ruby"},
		{Language: "PHP"},
		{Language: "Rust"},
		{Language: "Shell"},
		{Language: "C"},
		{Language: ""},
	}

	got := CalculateLanguageStatistics(repositories)

	total := got.UnknownPercentage + got.OtherPercentage

	count := got.UnknownLanguages + got.OtherLanguages

	for _, language := range got.Languages {
		total += language.Percentage
		count += language.Count
	}

	assertLanguagePercentage(t, total, 100)

	if count != len(repositories) {
		t.Errorf("Total des projets incorrect : %d", count)
	}
}

// Test 11 : conservation de la collection originale.
func TestLanguageStatisticsDoesNotModifyRepositories(t *testing.T) {

	repositories := []models.Repository{
		{ID: 1, Name: "Project A", Language: "Go"},
		{ID: 2, Name: "Project B", Language: " python "},
		{ID: 3, Name: "Project C", Language: "GO"},
	}

	original := cloneRepositories(repositories)

	CalculateLanguageStatistics(repositories)

	if !reflect.DeepEqual(repositories, original) {
		t.Error("La collection originale a été modifiée")
	}
}

// Test 12 : cohérence avec les statistiques FT6.
func TestLanguageStatisticsConsistencyWithFT6(t *testing.T) {

	repositories := []models.Repository{
		{Language: "Go"},
		{Language: "GO"},
		{Language: "Python"},
		{Language: " python "},
		{Language: "Java"},
		{Language: ""},
		{Language: " "},
	}

	ft6 := CalculateRepositoryStatistics(repositories)
	ft7 := CalculateLanguageStatistics(repositories)

	if ft6.TotalRepositories != ft7.TotalRepositories {
		t.Error("Le nombre total de projets diffère entre FT6 et FT7")
	}

	if ft6.DistinctLanguages != ft7.DistinctLanguages {
		t.Error("Le nombre de langages distincts diffère entre FT6 et FT7")
	}
}
