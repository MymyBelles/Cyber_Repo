package services

import (
	"reflect"
	"testing"

	"github.com/MymyBelles/Cyber_Repo/models"
)

// Vérifie le classement décroissant par étoiles.
func TestGetTopRepositoriesOrder(t *testing.T) {

	repositories := []models.Repository{
		{Name: "Projet A", StargazersCount: 120},
		{Name: "Projet B", StargazersCount: 850},
		{Name: "Projet C", StargazersCount: 350},
		{Name: "Projet D", StargazersCount: 1200},
		{Name: "Projet E", StargazersCount: 600},
	}

	results := GetTopRepositories(repositories)

	expected := []string{
		"Projet D",
		"Projet B",
		"Projet E",
		"Projet C",
		"Projet A",
	}

	if len(results) != len(expected) {
		t.Fatalf(
			"Nombre de résultats : obtenu %d, attendu %d",
			len(results),
			len(expected),
		)
	}

	for index, name := range expected {

		if results[index].Name != name {
			t.Errorf(
				"Position %d : obtenu %s, attendu %s",
				index+1,
				results[index].Name,
				name,
			)
		}
	}
}

// Vérifie la limitation à dix projets.
func TestGetTopRepositoriesLimit(t *testing.T) {

	repositories := make([]models.Repository, 15)

	for index := range repositories {

		repositories[index] = models.Repository{
			ID:              int64(index + 1),
			StargazersCount: index + 1,
		}
	}

	results := GetTopRepositories(repositories)

	if len(results) != 10 {
		t.Fatalf(
			"Nombre de projets : obtenu %d, attendu 10",
			len(results),
		)
	}

	for index, repository := range results {

		expectedStars := 15 - index

		if repository.StargazersCount != expectedStars {
			t.Errorf(
				"Position %d : obtenu %d étoiles, attendu %d",
				index+1,
				repository.StargazersCount,
				expectedStars,
			)
		}
	}
}

// Vérifie l'attribution des rangs.
func TestGetTopRepositoriesRanks(t *testing.T) {

	repositories := []models.Repository{
		{Name: "A", StargazersCount: 10},
		{Name: "B", StargazersCount: 30},
		{Name: "C", StargazersCount: 20},
	}

	results := GetTopRepositories(repositories)

	if len(results) != len(repositories) {
		t.Fatalf("Nombre de résultats incorrect")
	}

	for index, repository := range results {

		if repository.Rank != index+1 {
			t.Errorf(
				"Rang obtenu %d, attendu %d",
				repository.Rank,
				index+1,
			)
		}
	}
}

// Vérifie une collection vide.
func TestGetTopRepositoriesEmpty(t *testing.T) {

	results := GetTopRepositories(
		[]models.Repository{},
	)

	if len(results) != 0 {
		t.Error("Le classement devrait être vide")
	}
}

// Vérifie une collection nil.
func TestGetTopRepositoriesNil(t *testing.T) {

	results := GetTopRepositories(nil)

	if len(results) != 0 {
		t.Error("Le classement devrait être vide")
	}
}

// Vérifie une collection contenant un seul projet.
func TestGetTopRepositoriesSingle(t *testing.T) {

	repositories := []models.Repository{
		{Name: "Unique", StargazersCount: 50},
	}

	results := GetTopRepositories(repositories)

	if len(results) != 1 {
		t.Fatalf("Un seul résultat est attendu")
	}

	if results[0].Name != "Unique" ||
		results[0].Rank != 1 {

		t.Error("Le projet ou son rang est incorrect")
	}
}

// Vérifie la stabilité du tri en cas d'égalité.
func TestGetTopRepositoriesEqualStars(t *testing.T) {

	repositories := []models.Repository{
		{Name: "B", StargazersCount: 100},
		{Name: "A", StargazersCount: 100},
		{Name: "C", StargazersCount: 200},
	}

	results := GetTopRepositories(repositories)

	expected := []string{"C", "B", "A"}

	if len(results) != len(expected) {
		t.Fatalf("Nombre de résultats incorrect")
	}

	for index, name := range expected {

		if results[index].Name != name {
			t.Errorf(
				"Position %d : obtenu %s, attendu %s",
				index+1,
				results[index].Name,
				name,
			)
		}
	}
}

// Vérifie les projets sans étoile.
func TestGetTopRepositoriesZeroStars(t *testing.T) {

	repositories := []models.Repository{
		{Name: "A", StargazersCount: 0},
		{Name: "B", StargazersCount: 10},
		{Name: "C", StargazersCount: 0},
	}

	results := GetTopRepositories(repositories)

	if len(results) != 3 {
		t.Fatalf("Trois résultats sont attendus")
	}

	if results[0].Name != "B" ||
		results[1].Name != "A" ||
		results[2].Name != "C" {

		t.Error("Le classement des projets est incorrect")
	}
}

// Vérifie la conservation des projets archivés.
func TestGetTopRepositoriesArchived(t *testing.T) {

	repositories := []models.Repository{
		{
			Name:            "Archive",
			StargazersCount: 500,
			Archived:        true,
		},
		{
			Name:            "Active",
			StargazersCount: 100,
			Archived:        false,
		},
	}

	results := GetTopRepositories(repositories)

	if len(results) != 2 {
		t.Fatalf("Deux résultats sont attendus")
	}

	if results[0].Name != "Archive" ||
		!results[0].Archived {

		t.Error("Le projet archivé devrait être premier")
	}
}

// Vérifie la conservation des informations du projet.
func TestGetTopRepositoriesPreservesData(t *testing.T) {

	repository := models.Repository{
		ID:              42,
		Name:            "CyberProject",
		FullName:        "OWASP/CyberProject",
		Description:     "Projet de cybersécurité",
		Language:        "Go",
		StargazersCount: 500,
		ForksCount:      75,
		HTMLURL:         "https://github.com/OWASP/CyberProject",
		Owner: models.Owner{
			Login: "OWASP",
		},
	}

	results := GetTopRepositories(
		[]models.Repository{repository},
	)

	if len(results) != 1 {
		t.Fatalf("Un seul résultat est attendu")
	}

	if !reflect.DeepEqual(
		results[0].Repository,
		repository,
	) {
		t.Error("Les données du projet ont été modifiées")
	}
}

// Vérifie que le classement ne modifie pas
// la collection originale.
func TestGetTopRepositoriesDoesNotModifyOriginal(t *testing.T) {

	repositories := []models.Repository{
		{Name: "A", StargazersCount: 10},
		{Name: "B", StargazersCount: 50},
		{Name: "C", StargazersCount: 20},
	}

	original := cloneRepositories(repositories)

	results := GetTopRepositories(repositories)

	if len(results) != len(repositories) {
		t.Fatalf("Nombre de résultats incorrect")
	}

	if !reflect.DeepEqual(repositories, original) {
		t.Error("La collection originale a été modifiée")
	}

	results[0].Name = "Modification"

	if !reflect.DeepEqual(repositories, original) {
		t.Error("Le résultat modifie la collection originale")
	}
}
