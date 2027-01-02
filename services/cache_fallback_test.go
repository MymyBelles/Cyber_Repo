package services

import (
	"errors"
	"io"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/MymyBelles/Cyber_Repo/models"
)

// fallbackTransport simule les réponses de GitHub.
type fallbackTransport struct {
	Requests   int
	Offline    bool
	StatusCode int
	Body       string
}

func (m *fallbackTransport) RoundTrip(
	req *http.Request,
) (*http.Response, error) {
	m.Requests++

	if m.Offline {
		return nil, errors.New("API GitHub indisponible")
	}

	statusCode := m.StatusCode

	if statusCode == 0 {
		statusCode = http.StatusOK
	}

	return &http.Response{
		StatusCode: statusCode,
		Header:     make(http.Header),
		Body:       io.NopCloser(strings.NewReader(m.Body)),
		Request:    req,
	}, nil
}

// prepareFallbackTest prépare un environnement isolé.
func prepareFallbackTest(
	t *testing.T,
	withCache bool,
) (string, *fallbackTransport, time.Time) {
	t.Helper()

	resetRateLimitForTest(t)

	org := t.Name()
	originalClient := githubClient

	transport := &fallbackTransport{
		Body: `[{"id":2,"name":"NewRepository"}]`,
	}

	githubClient = &http.Client{
		Transport: transport,
		Timeout:   10 * time.Second,
	}

	updatedAt := time.Now().Add(-time.Hour)

	cacheMutex.Lock()

	delete(cache, org)

	if withCache {
		cache[org] = repositoryCache{
			Repositories: []models.Repository{
				{
					ID:   1,
					Name: "OldRepository",
					License: &models.License{
						Key:  "mit",
						Name: "MIT License",
					},
				},
			},
			UpdatedAt: updatedAt,
			ExpiresAt: updatedAt.Add(cacheDuration),
		}
	}

	cacheMutex.Unlock()

	t.Cleanup(func() {
		githubClient = originalClient

		cacheMutex.Lock()
		delete(cache, org)
		cacheMutex.Unlock()
	})

	return org, transport, updatedAt
}

// Test 1 : cache valide.
func TestCacheFallbackFresh(t *testing.T) {
	org, transport, updatedAt := prepareFallbackTest(t, true)

	cacheMutex.Lock()

	entry := cache[org]
	entry.ExpiresAt = time.Now().Add(cacheDuration)
	cache[org] = entry

	cacheMutex.Unlock()

	result, err := GetCachedRepositoriesWithStatus(org)

	if err != nil {
		t.Fatal(err)
	}

	if result.IsStale {
		t.Fatal("Le cache valide est indiqué comme obsolète")
	}

	if len(result.Repositories) != 1 {
		t.Fatal("Nombre de dépôts incorrect")
	}

	if !result.UpdatedAt.Equal(updatedAt) {
		t.Fatal("Date de récupération incorrecte")
	}

	if transport.Requests != 0 {
		t.Fatal("Appel API inutile")
	}
}

// Test 2 : API hors ligne avec cache disponible.
func TestCacheFallbackOffline(t *testing.T) {
	org, transport, _ := prepareFallbackTest(t, true)

	transport.Offline = true

	result, err := GetCachedRepositoriesWithStatus(org)

	if err != nil {
		t.Fatal(err)
	}

	if !result.IsStale {
		t.Fatal("Les données devraient être obsolètes")
	}

	if len(result.Repositories) != 1 ||
		result.Repositories[0].Name != "OldRepository" {
		t.Fatal("Anciennes données incorrectes")
	}

	if transport.Requests != 1 {
		t.Fatal("Nombre de requêtes incorrect")
	}
}

// Test 3 : API hors ligne sans cache disponible.
func TestCacheFallbackWithoutCache(t *testing.T) {
	org, transport, _ := prepareFallbackTest(t, false)

	transport.Offline = true

	result, err := GetCachedRepositoriesWithStatus(org)

	if err == nil {
		t.Fatal("Une erreur était attendue")
	}

	if len(result.Repositories) != 0 {
		t.Fatal("Aucune donnée ne devrait être disponible")
	}
}

// Test 4 : quota GitHub dépassé.
func TestCacheFallbackRateLimit(t *testing.T) {
	org, transport, _ := prepareFallbackTest(t, true)

	transport.StatusCode = http.StatusTooManyRequests
	transport.Body = `{"message":"API rate limit exceeded"}`

	result, err := GetCachedRepositoriesWithStatus(org)

	if err != nil {
		t.Fatal(err)
	}

	if !result.IsStale {
		t.Fatal("Le cache de secours devrait être utilisé")
	}

	if len(result.Repositories) != 1 ||
		result.Repositories[0].Name != "OldRepository" {
		t.Fatal("Données de secours incorrectes")
	}
}

// Test 5 : temporisation après un échec.
func TestCacheFallbackRetryDelay(t *testing.T) {
	org, transport, _ := prepareFallbackTest(t, true)

	transport.Offline = true

	_, err := GetCachedRepositoriesWithStatus(org)

	if err != nil {
		t.Fatal(err)
	}

	requests := transport.Requests

	for i := 0; i < 5; i++ {
		result, err := GetCachedRepositoriesWithStatus(org)

		if err != nil {
			t.Fatal(err)
		}

		if !result.IsStale {
			t.Fatal("Les données devraient rester obsolètes")
		}
	}

	if transport.Requests != requests {
		t.Fatal("Nouvel appel API pendant la temporisation")
	}

	cacheMutex.Lock()
	retryAt := cache[org].RetryAt
	cacheMutex.Unlock()

	if !time.Now().Before(retryAt) {
		t.Fatal("La temporisation est incorrecte")
	}
}

// Test 6 : retour de l'API.
func TestCacheFallbackRecovery(t *testing.T) {
	org, transport, updatedAt := prepareFallbackTest(t, true)

	transport.Offline = true

	_, err := GetCachedRepositoriesWithStatus(org)

	if err != nil {
		t.Fatal(err)
	}

	transport.Offline = false

	// Simulation de la fin de la temporisation.
	cacheMutex.Lock()

	entry := cache[org]
	entry.RetryAt = time.Now().Add(-time.Second)
	cache[org] = entry

	cacheMutex.Unlock()

	result, err := GetCachedRepositoriesWithStatus(org)

	if err != nil {
		t.Fatal(err)
	}

	if result.IsStale {
		t.Fatal("Les nouvelles données ne sont pas obsolètes")
	}

	if len(result.Repositories) != 1 ||
		result.Repositories[0].Name != "NewRepository" {
		t.Fatal("Le cache n'a pas été actualisé")
	}

	if !result.UpdatedAt.After(updatedAt) {
		t.Fatal("La date de récupération n'a pas été actualisée")
	}

	cacheMutex.Lock()
	retryAt := cache[org].RetryAt
	cacheMutex.Unlock()

	if !retryAt.IsZero() {
		t.Fatal("La temporisation devrait être réinitialisée")
	}
}

// Test 7 : préservation de la date originale.
func TestCacheFallbackTimestamp(t *testing.T) {
	org, transport, updatedAt := prepareFallbackTest(t, true)

	transport.Offline = true

	result, err := GetCachedRepositoriesWithStatus(org)

	if err != nil {
		t.Fatal(err)
	}

	if !result.UpdatedAt.Equal(updatedAt) {
		t.Fatal("La date originale a été modifiée")
	}

	cacheMutex.Lock()
	expiresAt := cache[org].ExpiresAt
	cacheMutex.Unlock()

	if !expiresAt.Equal(updatedAt.Add(cacheDuration)) {
		t.Fatal("La date d'expiration a été modifiée")
	}
}

// Test 8 : protection des données de secours.
func TestCacheFallbackDataProtection(t *testing.T) {
	org, transport, _ := prepareFallbackTest(t, true)

	transport.Offline = true

	result, err := GetCachedRepositoriesWithStatus(org)

	if err != nil {
		t.Fatal(err)
	}

	if len(result.Repositories) != 1 {
		t.Fatal("Nombre de dépôts incorrect")
	}

	result.Repositories[0].Name = "ModifiedRepository"

	secondResult, err := GetCachedRepositoriesWithStatus(org)

	if err != nil {
		t.Fatal(err)
	}

	if len(secondResult.Repositories) != 1 ||
		secondResult.Repositories[0].Name != "OldRepository" {
		t.Fatal("Le cache original a été modifié")
	}
}

// Test 9 : protection des licences.
func TestCacheFallbackLicenseProtection(t *testing.T) {
	org, transport, _ := prepareFallbackTest(t, true)

	transport.Offline = true

	result, err := GetCachedRepositoriesWithStatus(org)

	if err != nil {
		t.Fatal(err)
	}

	if len(result.Repositories) != 1 ||
		result.Repositories[0].License == nil {
		t.Fatal("Licence introuvable")
	}

	result.Repositories[0].License.Name = "Modified License"

	secondResult, err := GetCachedRepositoriesWithStatus(org)

	if err != nil {
		t.Fatal(err)
	}

	if len(secondResult.Repositories) != 1 ||
		secondResult.Repositories[0].License == nil ||
		secondResult.Repositories[0].License.Name != "MIT License" {
		t.Fatal("La licence originale a été modifiée")
	}
}

// Test 10 : cache existant sans dépôt.
func TestCacheFallbackEmptyRepositories(t *testing.T) {
	org, transport, _ := prepareFallbackTest(t, true)

	transport.Offline = true

	cacheMutex.Lock()

	entry := cache[org]
	entry.Repositories = []models.Repository{}
	cache[org] = entry

	cacheMutex.Unlock()

	result, err := GetCachedRepositoriesWithStatus(org)

	if err != nil {
		t.Fatal(err)
	}

	if !result.IsStale {
		t.Fatal("Le cache devrait être obsolète")
	}

	if len(result.Repositories) != 0 {
		t.Fatal("Le cache devrait être vide")
	}
}
