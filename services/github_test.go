package services

import (
	"os"
	"testing"
)

func TestGetRepositories(t *testing.T) {
	if os.Getenv("TEST_GITHUB_API") != "1" {
		t.Skip("Test nécessitant une connexion à GitHub")
	}

	repositories, err := GetRepositories("OWASP")

	if err != nil {
		t.Fatalf("Erreur de récupération des dépôts : %v", err)
	}

	if len(repositories) == 0 {
		t.Fatal("Aucun dépôt récupéré")
	}

	if repositories[0].Name == "" {
		t.Fatal("Le nom du premier dépôt est vide")
	}

	t.Logf("Nombre de dépôts récupérés : %d", len(repositories))
	t.Logf("Premier dépôt : %s", repositories[0].Name)
}

func TestGetRepository(t *testing.T) {
	if os.Getenv("TEST_GITHUB_API") != "1" {
		t.Skip("Test nécessitant une connexion à GitHub")
	}

	repository, err := GetRepository("OWASP", "EnDe")

	if err != nil {
		t.Fatalf("Erreur de récupération du dépôt : %v", err)
	}

	if repository.Name != "EnDe" {
		t.Fatalf("Nom du dépôt inattendu : %s", repository.Name)
	}

	if repository.Owner.Login != "OWASP" {
		t.Fatalf("Propriétaire inattendu : %s", repository.Owner.Login)
	}

	if repository.ID <= 0 {
		t.Fatal("Identifiant du dépôt invalide")
	}

	t.Logf("Identifiant : %d", repository.ID)
	t.Logf("Nom : %s", repository.Name)
	t.Logf("Propriétaire : %s", repository.Owner.Login)
	t.Logf("Description : %s", repository.Description)
	t.Logf("Langage principal : %s", repository.Language)
	t.Logf("Nombre d'étoiles : %d", repository.StargazersCount)
}

func TestGetLanguages(t *testing.T) {
	if os.Getenv("TEST_GITHUB_API") != "1" {
		t.Skip("Test nécessitant une connexion à GitHub")
	}

	languages, err := GetLanguages("OWASP", "EnDe")

	if err != nil {
		t.Fatalf("Erreur de récupération des langages : %v", err)
	}

	if len(languages) == 0 {
		t.Fatal("Aucun langage récupéré")
	}

	total := 0

	for language, bytes := range languages {
		if bytes <= 0 {
			t.Fatalf("Nombre d'octets invalide pour %s", language)
		}

		total += bytes

		t.Logf("%s : %d octets", language, bytes)
	}

	t.Logf("Nombre de langages : %d", len(languages))
	t.Logf("Nombre total d'octets : %d", total)
}
