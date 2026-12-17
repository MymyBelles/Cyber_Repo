package services

import (
	"fmt"
	"io"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/MymyBelles/Cyber_Repo/models"
)

type mockTransport struct {
	Requests int
}

func (m *mockTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	m.Requests++

	return &http.Response{
		StatusCode: http.StatusOK,
		Header:     make(http.Header),
		Body: io.NopCloser(strings.NewReader(
			`[{"id":2,"name":"MockRepository"}]`,
		)),
		Request: req,
	}, nil
}

func TestCacheHit(t *testing.T) {
	org := "test-organisation"

	cacheMutex.Lock()

	cache[org] = repositoryCache{
		Repositories: []models.Repository{
			{
				ID:   1,
				Name: "TestRepository",
			},
		},
		ExpiresAt: time.Now().Add(cacheDuration),
	}

	cacheMutex.Unlock()

	t.Cleanup(func() {
		cacheMutex.Lock()
		delete(cache, org)
		cacheMutex.Unlock()
	})

	repositories, err := GetCachedRepositories(org)

	if err != nil {
		t.Fatalf("Erreur de récupération du cache : %v", err)
	}

	if len(repositories) != 1 {
		t.Fatalf("Nombre de dépôts inattendu : %d", len(repositories))
	}

	if repositories[0].Name != "TestRepository" {
		t.Fatal("Le dépôt récupéré est incorrect")
	}

	t.Log("Cache valide : dépôt récupéré avec succès")
}

func TestCacheMiss(t *testing.T) {
	org := "test-cache-miss"

	originalClient := githubClient

	transport := &mockTransport{}

	githubClient = &http.Client{
		Transport: transport,
		Timeout:   10 * time.Second,
	}

	cacheMutex.Lock()
	delete(cache, org)
	cacheMutex.Unlock()

	t.Cleanup(func() {
		githubClient = originalClient

		cacheMutex.Lock()
		delete(cache, org)
		cacheMutex.Unlock()
	})

	repositories, err := GetCachedRepositories(org)

	if err != nil {
		t.Fatalf("Erreur de récupération : %v", err)
	}

	if len(repositories) != 1 {
		t.Fatalf("Nombre de dépôts inattendu : %d", len(repositories))
	}

	if repositories[0].Name != "MockRepository" {
		t.Fatal("Le dépôt récupéré est incorrect")
	}

	if transport.Requests != 1 {
		t.Fatalf("Nombre de requêtes inattendu : %d", transport.Requests)
	}

	_, err = GetCachedRepositories(org)

	if err != nil {
		t.Fatalf("Erreur de lecture du cache : %v", err)
	}

	if transport.Requests != 1 {
		t.Fatal("Une requête API supplémentaire a été effectuée")
	}

	t.Log("Cache vide : récupération API réussie")
	t.Log("Deuxième récupération : utilisation du cache")
	t.Logf("Nombre total de requêtes HTTP : %d", transport.Requests)
}

func TestCacheExpired(t *testing.T) {
	org := "test-cache-expired"

	originalClient := githubClient

	transport := &mockTransport{}

	githubClient = &http.Client{
		Transport: transport,
		Timeout:   10 * time.Second,
	}

	cacheMutex.Lock()

	cache[org] = repositoryCache{
		Repositories: []models.Repository{
			{
				ID:   3,
				Name: "OldRepository",
			},
		},
		ExpiresAt: time.Now().Add(-1 * time.Minute),
	}

	cacheMutex.Unlock()

	t.Cleanup(func() {
		githubClient = originalClient

		cacheMutex.Lock()
		delete(cache, org)
		cacheMutex.Unlock()
	})

	repositories, err := GetCachedRepositories(org)

	if err != nil {
		t.Fatalf("Erreur de renouvellement du cache : %v", err)
	}

	if len(repositories) != 1 {
		t.Fatalf("Nombre de dépôts inattendu : %d", len(repositories))
	}

	if repositories[0].Name != "MockRepository" {
		t.Fatal("Le cache expiré n'a pas été actualisé")
	}

	if transport.Requests != 1 {
		t.Fatalf("Nombre de requêtes inattendu : %d", transport.Requests)
	}

	cacheMutex.Lock()
	updatedCache, exists := cache[org]
	cacheMutex.Unlock()

	if !exists {
		t.Fatal("Le cache actualisé est introuvable")
	}

	if !time.Now().Before(updatedCache.ExpiresAt) {
		t.Fatal("La nouvelle date d'expiration est invalide")
	}

	t.Log("Cache expiré : anciennes données détectées")
	t.Log("Nouvelles données récupérées avec succès")
	t.Log("Durée de validité du cache renouvelée")
	t.Logf("Nombre total de requêtes HTTP : %d", transport.Requests)
}
func TestCacheDataProtection(t *testing.T) {
	org := "test-cache-protection"

	cacheMutex.Lock()

	cache[org] = repositoryCache{
		Repositories: []models.Repository{
			{
				ID:   1,
				Name: "OriginalRepository",
			},
		},
		ExpiresAt: time.Now().Add(cacheDuration),
	}

	cacheMutex.Unlock()

	t.Cleanup(func() {
		cacheMutex.Lock()
		delete(cache, org)
		cacheMutex.Unlock()
	})

	repositories, err := GetCachedRepositories(org)

	if err != nil {
		t.Fatalf("Erreur de récupération : %v", err)
	}

	if len(repositories) != 1 {
		t.Fatal("Nombre de dépôts incorrect")
	}

	repositories[0].Name = "ModifiedRepository"

	cachedRepositories, err := GetCachedRepositories(org)

	if err != nil {
		t.Fatalf("Erreur de lecture du cache : %v", err)
	}

	if len(cachedRepositories) != 1 {
		t.Fatal("Nombre de dépôts incorrect dans le cache")
	}

	if cachedRepositories[0].Name != "OriginalRepository" {
		t.Fatal("Les données originales du cache ont été modifiées")
	}

	t.Log("Modification de la copie réussie")
	t.Log("Données originales du cache préservées")
}

func TestCacheConcurrentAccess(t *testing.T) {
	org := "test-cache-concurrent"

	originalClient := githubClient

	transport := &mockTransport{}

	githubClient = &http.Client{
		Transport: transport,
		Timeout:   10 * time.Second,
	}

	cacheMutex.Lock()
	delete(cache, org)
	cacheMutex.Unlock()

	t.Cleanup(func() {
		githubClient = originalClient

		cacheMutex.Lock()
		delete(cache, org)
		cacheMutex.Unlock()
	})

	const users = 10

	start := make(chan struct{})
	results := make(chan error, users)

	for i := 0; i < users; i++ {
		go func() {
			<-start

			repositories, err := GetCachedRepositories(org)

			if err != nil {
				results <- err
				return
			}

			if len(repositories) != 1 ||
				repositories[0].Name != "MockRepository" {

				results <- fmt.Errorf("données incorrectes")
				return
			}

			results <- nil
		}()
	}

	close(start)

	for i := 0; i < users; i++ {
		if err := <-results; err != nil {
			t.Errorf("Erreur utilisateur : %v", err)
		}
	}

	if transport.Requests != 1 {
		t.Fatalf("Nombre de requêtes inattendu : %d", transport.Requests)
	}

	t.Logf("Nombre d'utilisateurs simultanés : %d", users)
	t.Logf("Nombre total de requêtes HTTP : %d", transport.Requests)
	t.Log("Accès simultanés au cache réussis")
}

func BenchmarkCacheHit(b *testing.B) {
	org := "benchmark-cache"

	repositories := make([]models.Repository, 1450)

	for i := range repositories {
		repositories[i] = models.Repository{
			ID:   int64(i + 1),
			Name: fmt.Sprintf("Repository-%d", i+1),
			License: &models.License{
				Key:  "mit",
				Name: "MIT License",
			},
		}
	}

	cacheMutex.Lock()

	cache[org] = repositoryCache{
		Repositories: repositories,
		ExpiresAt:    time.Now().Add(cacheDuration),
	}

	cacheMutex.Unlock()

	b.Cleanup(func() {
		cacheMutex.Lock()
		delete(cache, org)
		cacheMutex.Unlock()
	})

	b.ReportAllocs()

	for b.Loop() {
		result, err := GetCachedRepositories(org)

		if err != nil {
			b.Fatalf("Erreur de récupération : %v", err)
		}

		if len(result) != 1450 {
			b.Fatal("Nombre de dépôts incorrect")
		}
	}
}

func TestCacheLicenseProtection(t *testing.T) {
	org := "test-cache-license"

	cacheMutex.Lock()

	cache[org] = repositoryCache{
		Repositories: []models.Repository{
			{
				ID:   1,
				Name: "TestRepository",
				License: &models.License{
					Key:  "mit",
					Name: "MIT License",
				},
			},
			{
				ID:   2,
				Name: "RepositoryWithoutLicense",
			},
		},
		ExpiresAt: time.Now().Add(cacheDuration),
	}

	cacheMutex.Unlock()

	t.Cleanup(func() {
		cacheMutex.Lock()
		delete(cache, org)
		cacheMutex.Unlock()
	})

	repositories, err := GetCachedRepositories(org)

	if err != nil {
		t.Fatalf("Erreur de récupération : %v", err)
	}

	if len(repositories) != 2 {
		t.Fatal("Nombre de dépôts incorrect")
	}

	if repositories[0].License == nil {
		t.Fatal("La licence est introuvable")
	}

	repositories[0].License.Name = "Modified License"
	repositories[0].License.Key = "modified"

	cachedRepositories, err := GetCachedRepositories(org)

	if err != nil {
		t.Fatalf("Erreur de lecture du cache : %v", err)
	}

	if len(cachedRepositories) != 2 {
		t.Fatal("Nombre de dépôts incorrect dans le cache")
	}

	if cachedRepositories[0].License == nil {
		t.Fatal("La licence originale est introuvable")
	}

	if cachedRepositories[0].License.Name != "MIT License" {
		t.Fatal("Le nom de la licence originale a été modifié")
	}

	if cachedRepositories[0].License.Key != "mit" {
		t.Fatal("La clé de la licence originale a été modifiée")
	}

	if cachedRepositories[1].License != nil {
		t.Fatal("Une licence inexistante a été modifiée")
	}

	t.Log("Modification de la licence copiée réussie")
	t.Log("Licence originale du cache préservée")
	t.Log("Dépôt sans licence correctement géré")
}
