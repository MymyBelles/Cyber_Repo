package services

import (
	"errors"
	"io"
	"net/http"
	"strings"
	"testing"
	"time"
)

func TestRateLimitGuardAvailable(t *testing.T) {
	resetRateLimitForTest(t)

	if err := checkRateLimit(); err != nil {
		t.Fatalf("L'API devrait être disponible : %v", err)
	}

	t.Log("Requête autorisée en l'absence de blocage")
}

func TestRateLimitGuardQuotaExhausted(t *testing.T) {
	resetRateLimitForTest(t)

	resetAt := time.Now().Add(30 * time.Minute)

	info := RateLimitInfo{
		Limit:     60,
		Remaining: 0,
		Used:      60,
		ResetAt:   resetAt,
	}

	blockRateLimit(info)

	err := checkRateLimit()

	var apiError *GitHubAPIError

	if !errors.As(err, &apiError) {
		t.Fatal("Une erreur de quota était attendue")
	}

	if !apiError.RateLimitExceeded {
		t.Fatal("Le blocage du quota n'a pas été détecté")
	}

	if !apiError.RateLimit.ResetAt.Equal(resetAt) {
		t.Fatal("Date de fin du blocage incorrecte")
	}

	t.Log("Blocage activé jusqu'à la réinitialisation du quota")
}

func TestRateLimitGuardRetryAfter(t *testing.T) {
	resetRateLimitForTest(t)

	before := time.Now()

	info := RateLimitInfo{
		Remaining:  57,
		RetryAfter: 60 * time.Second,
	}

	blockRateLimit(info)

	after := time.Now()

	err := checkRateLimit()

	var apiError *GitHubAPIError

	if !errors.As(err, &apiError) {
		t.Fatal("Une erreur de limitation était attendue")
	}

	blockedUntil := apiError.RateLimit.ResetAt

	if blockedUntil.Before(before.Add(time.Minute)) ||
		blockedUntil.After(after.Add(time.Minute)) {
		t.Fatal("Le délai Retry-After n'est pas respecté")
	}

	t.Log("Délai Retry-After correctement respecté")
}

func TestRateLimitGuardDefaultWait(t *testing.T) {
	resetRateLimitForTest(t)

	before := time.Now()

	blockRateLimit(parseRateLimit(nil))

	after := time.Now()

	err := checkRateLimit()

	var apiError *GitHubAPIError

	if !errors.As(err, &apiError) {
		t.Fatal("Une erreur de limitation était attendue")
	}

	blockedUntil := apiError.RateLimit.ResetAt

	if blockedUntil.Before(before.Add(time.Minute)) ||
		blockedUntil.After(after.Add(time.Minute)) {
		t.Fatal("Le délai par défaut est incorrect")
	}

	t.Log("Blocage par défaut d'une minute correctement appliqué")
}

func TestRateLimitGuardExtension(t *testing.T) {
	resetRateLimitForTest(t)

	shortReset := time.Now().Add(time.Minute)
	longReset := time.Now().Add(30 * time.Minute)

	blockRateLimit(RateLimitInfo{
		Remaining: 0,
		ResetAt:   shortReset,
	})

	blockRateLimit(RateLimitInfo{
		Remaining: 0,
		ResetAt:   longReset,
	})

	blockRateLimit(RateLimitInfo{
		Remaining: 0,
		ResetAt:   shortReset,
	})

	err := checkRateLimit()

	var apiError *GitHubAPIError

	if !errors.As(err, &apiError) {
		t.Fatal("Une erreur de limitation était attendue")
	}

	if !apiError.RateLimit.ResetAt.Equal(longReset) {
		t.Fatal("Le blocage le plus long n'a pas été conservé")
	}

	t.Log("Prolongation du blocage correctement gérée")
	t.Log("La durée la plus longue est conservée")
}

func TestRateLimitGuardExpired(t *testing.T) {
	resetRateLimitForTest(t)

	rateLimitMutex.Lock()
	rateLimitBlockedUntil = time.Now().Add(-time.Minute)
	rateLimitMutex.Unlock()

	if err := checkRateLimit(); err != nil {
		t.Fatalf("Le blocage devrait être expiré : %v", err)
	}

	rateLimitMutex.Lock()
	isReset := rateLimitBlockedUntil.IsZero()
	rateLimitMutex.Unlock()

	if !isReset {
		t.Fatal("La date de blocage devrait être réinitialisée")
	}

	t.Log("Expiration du blocage correctement détectée")
	t.Log("Les nouvelles requêtes sont autorisées")
}

type guardMockTransport struct {
	Requests   int
	StatusCode int
	Headers    http.Header
}

func (m *guardMockTransport) RoundTrip(
	req *http.Request,
) (*http.Response, error) {
	m.Requests++

	return &http.Response{
		StatusCode: m.StatusCode,
		Header:     m.Headers,
		Body: io.NopCloser(
			strings.NewReader(`{"name":"MockRepository"}`),
		),
		Request: req,
	}, nil
}

func TestRateLimitGuardBlocksHTTP(t *testing.T) {
	resetRateLimitForTest(t)

	originalClient := githubClient

	headers := make(http.Header)
	headers.Set("Retry-After", "60")

	transport := &guardMockTransport{
		StatusCode: http.StatusTooManyRequests,
		Headers:    headers,
	}

	githubClient = &http.Client{
		Transport: transport,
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

	var apiError *GitHubAPIError

	if !errors.As(err, &apiError) ||
		!apiError.RateLimitExceeded {
		t.Fatal("La limitation initiale devrait être détectée")
	}

	if transport.Requests != 1 {
		t.Fatal("Une seule requête HTTP était attendue")
	}

	err = fetchGitHub(
		"/repos/OWASP/AnotherRepository",
		&result,
	)

	apiError = nil

	if !errors.As(err, &apiError) ||
		!apiError.RateLimitExceeded {
		t.Fatal("La deuxième requête devrait être bloquée")
	}

	if transport.Requests != 1 {
		t.Fatal("Une requête HTTP supplémentaire a été envoyée")
	}

	t.Log("Première requête HTTP effectuée")
	t.Log("Deuxième requête bloquée localement")
	t.Logf("Nombre total d'appels HTTP simulés : %d", transport.Requests)
}

func TestRateLimitGuardLastSuccessfulRequest(t *testing.T) {
	resetRateLimitForTest(t)

	originalClient := githubClient

	headers := make(http.Header)

	headers.Set("X-RateLimit-Limit", "60")
	headers.Set("X-RateLimit-Remaining", "0")
	headers.Set("X-RateLimit-Used", "60")

	transport := &guardMockTransport{
		StatusCode: http.StatusOK,
		Headers:    headers,
	}

	githubClient = &http.Client{
		Transport: transport,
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

	if err != nil {
		t.Fatalf("La dernière requête devrait réussir : %v", err)
	}

	if result["name"] != "MockRepository" {
		t.Fatal("Les données JSON sont incorrectes")
	}

	err = fetchGitHub(
		"/repos/OWASP/AnotherRepository",
		&result,
	)

	var apiError *GitHubAPIError

	if !errors.As(err, &apiError) ||
		!apiError.RateLimitExceeded {
		t.Fatal("Le quota épuisé devrait bloquer la nouvelle requête")
	}

	if transport.Requests != 1 {
		t.Fatal("Une requête supplémentaire a été envoyée")
	}

	t.Log("Dernière requête autorisée réussie")
	t.Log("Épuisement du quota détecté")
	t.Log("Requête suivante bloquée localement")
}
