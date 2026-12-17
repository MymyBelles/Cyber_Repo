package services

import (
	"net/http"
	"testing"
	"time"
)

func TestParseRateLimit(t *testing.T) {
	headers := make(http.Header)

	headers.Set("X-RateLimit-Limit", "60")
	headers.Set("X-RateLimit-Remaining", "57")
	headers.Set("X-RateLimit-Used", "3")
	headers.Set("X-RateLimit-Reset", "1797342625")
	headers.Set("Retry-After", "60")

	info := parseRateLimit(headers)

	if info.Limit != 60 {
		t.Fatalf("Limite incorrecte : %d", info.Limit)
	}

	if info.Remaining != 57 {
		t.Fatalf("Quota restant incorrect : %d", info.Remaining)
	}

	if info.Used != 3 {
		t.Fatalf("Quota utilisé incorrect : %d", info.Used)
	}

	expectedReset := time.Unix(1797342625, 0).UTC()

	if !info.ResetAt.Equal(expectedReset) {
		t.Fatalf("Date de réinitialisation incorrecte : %v", info.ResetAt)
	}

	if info.RetryAfter != 60*time.Second {
		t.Fatalf("Délai incorrect : %v", info.RetryAfter)
	}

	t.Log("Informations de quota correctement récupérées")
	t.Logf("Limite : %d", info.Limit)
	t.Logf("Requêtes restantes : %d", info.Remaining)
	t.Logf("Requêtes utilisées : %d", info.Used)
	t.Logf("Réinitialisation : %v", info.ResetAt)
	t.Logf("Retry-After : %v", info.RetryAfter)
}

func TestParseRateLimitMissingHeaders(t *testing.T) {
	info := parseRateLimit(nil)

	if info.Limit != -1 || info.Remaining != -1 || info.Used != -1 {
		t.Fatal("Les quotas inconnus doivent être égaux à -1")
	}

	if !info.ResetAt.IsZero() {
		t.Fatal("La date de réinitialisation doit être vide")
	}

	if info.RetryAfter != 0 {
		t.Fatal("Le délai doit être égal à zéro")
	}

	t.Log("En-têtes absents correctement gérés")
}

func TestParseRateLimitInvalidHeaders(t *testing.T) {
	headers := make(http.Header)

	headers.Set("X-RateLimit-Limit", "invalid")
	headers.Set("X-RateLimit-Remaining", "-5")
	headers.Set("X-RateLimit-Used", "invalid")
	headers.Set("X-RateLimit-Reset", "invalid")
	headers.Set("Retry-After", "-10")

	info := parseRateLimit(headers)

	if info.Limit != -1 || info.Remaining != -1 || info.Used != -1 {
		t.Fatal("Les quotas invalides doivent être égaux à -1")
	}

	if !info.ResetAt.IsZero() {
		t.Fatal("La date invalide doit rester vide")
	}

	if info.RetryAfter != 0 {
		t.Fatal("Le délai invalide doit rester égal à zéro")
	}

	t.Log("En-têtes invalides correctement gérés")
}

func TestIsRateLimitExceeded(t *testing.T) {
	tests := []struct {
		Name       string
		StatusCode int
		Remaining  int
		RetryAfter time.Duration
		Expected   bool
	}{
		{
			"Acces_interdit",
			403, 57, 0, false,
		},
		{
			"Quota_epuise",
			403, 0, 0, true,
		},
		{
			"Limitation_secondaire",
			403, 57, 60 * time.Second, true,
		},
		{
			"Trop_de_requetes",
			429, -1, 0, true,
		},
		{
			"Derniere_requete_reussie",
			200, 0, 0, false,
		},
		{
			"Quota_inconnu",
			403, -1, 0, false,
		},
		{
			"Ressource_introuvable",
			404, 57, 0, false,
		},
	}

	for _, test := range tests {
		t.Run(test.Name, func(t *testing.T) {
			info := RateLimitInfo{
				Remaining:  test.Remaining,
				RetryAfter: test.RetryAfter,
			}

			result := isRateLimitExceeded(
				test.StatusCode,
				info,
			)

			if result != test.Expected {
				t.Fatalf(
					"Résultat incorrect : obtenu %t, attendu %t",
					result,
					test.Expected,
				)
			}

			t.Logf(
				"HTTP %d : limitation détectée = %t",
				test.StatusCode,
				result,
			)
		})
	}
}

type rateLimitMockTransport struct{}

func (m *rateLimitMockTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	headers := make(http.Header)

	headers.Set("X-RateLimit-Limit", "60")
	headers.Set("X-RateLimit-Remaining", "0")
	headers.Set("X-RateLimit-Used", "60")
	headers.Set("X-RateLimit-Reset", "1797342625")
	headers.Set("Retry-After", "60")

	return &http.Response{
		StatusCode: http.StatusForbidden,
		Header:     headers,
		Body:       http.NoBody,
		Request:    req,
	}, nil
}

func TestGitHubRateLimitIntegration(t *testing.T) {
	resetRateLimitForTest(t)
	originalClient := githubClient

	githubClient = &http.Client{
		Transport: &rateLimitMockTransport{},
		Timeout:   10 * time.Second,
	}

	t.Cleanup(func() {
		githubClient = originalClient
	})

	var result map[string]any

	err := fetchGitHub(
		"/repos/OWASP/TestRepository",
		&result,
	)

	if err == nil {
		t.Fatal("Une erreur de quota était attendue")
	}

	apiError, ok := err.(*GitHubAPIError)

	if !ok {
		t.Fatalf("Type d'erreur incorrect : %v", err)
	}

	if apiError.StatusCode != http.StatusForbidden {
		t.Fatal("Code HTTP incorrect")
	}

	if !apiError.RateLimitExceeded {
		t.Fatal("Le dépassement du quota n'a pas été détecté")
	}

	if apiError.Message != "Limite de requêtes API atteinte" {
		t.Fatalf("Message incorrect : %s", apiError.Message)
	}

	if apiError.RateLimit.Limit != 60 {
		t.Fatal("Limite incorrecte")
	}

	if apiError.RateLimit.Remaining != 0 {
		t.Fatal("Quota restant incorrect")
	}

	if apiError.RateLimit.Used != 60 {
		t.Fatal("Nombre de requêtes utilisées incorrect")
	}

	expectedReset := time.Unix(1797342625, 0).UTC()

	if !apiError.RateLimit.ResetAt.Equal(expectedReset) {
		t.Fatal("Date de réinitialisation incorrecte")
	}

	if apiError.RateLimit.RetryAfter != 60*time.Second {
		t.Fatal("Délai avant nouvelle tentative incorrect")
	}

	t.Log("Limitation API correctement détectée")
	t.Log("Informations de quota correctement transmises")
	t.Log("Message d'erreur adapté")
	t.Log("Intégration des quotas au client HTTP réussie")
}

func resetRateLimitForTest(t *testing.T) {
	t.Helper()

	rateLimitMutex.Lock()
	rateLimitBlockedUntil = time.Time{}
	rateLimitMutex.Unlock()

	t.Cleanup(func() {
		rateLimitMutex.Lock()
		rateLimitBlockedUntil = time.Time{}
		rateLimitMutex.Unlock()
	})
}
