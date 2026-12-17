package services

import (
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/MymyBelles/Cyber_Repo/models"
)

type errorMockTransport struct {
	StatusCode int
}

func (m *errorMockTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	return &http.Response{
		StatusCode: m.StatusCode,
		Header:     make(http.Header),
		Body:       io.NopCloser(strings.NewReader(`{}`)),
		Request:    req,
	}, nil
}

func TestGitHubHTTPErrors(t *testing.T) {
	tests := []struct {
		StatusCode int
		Message    string
	}{
		{400, "Requête incorrecte"},
		{401, "Authentification nécessaire ou invalide"},
		{403, "Accès interdit ou limite API atteinte"},
		{404, "Ressource GitHub introuvable"},
		{429, "Limite de requêtes API atteinte"},
		{500, "Service GitHub temporairement indisponible"},
		{502, "Service GitHub temporairement indisponible"},
		{503, "Service GitHub temporairement indisponible"},
		{504, "Service GitHub temporairement indisponible"},
		{418, "Erreur inattendue de l'API GitHub"},
	}

	for _, test := range tests {
		t.Run(fmt.Sprintf("HTTP_%d", test.StatusCode), func(t *testing.T) {
			resetRateLimitForTest(t)

			originalClient := githubClient

			githubClient = &http.Client{
				Transport: &errorMockTransport{
					StatusCode: test.StatusCode,
				},
				Timeout: 10 * time.Second,
			}

			t.Cleanup(func() {
				githubClient = originalClient
			})

			var repository models.Repository

			err := fetchGitHub(
				"/repos/OWASP/TestRepository",
				&repository,
			)

			if err == nil {
				t.Fatal("Une erreur HTTP était attendue")
			}

			var apiError *GitHubAPIError

			if !errors.As(err, &apiError) {
				t.Fatalf("Type d'erreur incorrect : %v", err)
			}

			if apiError.StatusCode != test.StatusCode {
				t.Fatalf(
					"Code HTTP incorrect : %d",
					apiError.StatusCode,
				)
			}

			if apiError.Message != test.Message {
				t.Fatalf(
					"Message incorrect : %s",
					apiError.Message,
				)
			}

			t.Logf(
				"HTTP %d correctement géré : %s",
				apiError.StatusCode,
				apiError.Message,
			)
		})
	}
}

type networkErrorTransport struct {
	Err error
}

func (m *networkErrorTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	return nil, m.Err
}

func TestGitHubNetworkError(t *testing.T) {
	originalClient := githubClient

	networkError := errors.New("connexion réseau indisponible")

	githubClient = &http.Client{
		Transport: &networkErrorTransport{
			Err: networkError,
		},
		Timeout: 10 * time.Second,
	}

	t.Cleanup(func() {
		githubClient = originalClient
	})

	var repository models.Repository

	err := fetchGitHub(
		"/repos/OWASP/TestRepository",
		&repository,
	)

	if err == nil {
		t.Fatal("Une erreur réseau était attendue")
	}

	if !errors.Is(err, networkError) {
		t.Fatalf("Erreur réseau originale non conservée : %v", err)
	}

	if !strings.Contains(err.Error(), "erreur de connexion à GitHub") {
		t.Fatalf("Message d'erreur incorrect : %v", err)
	}

	var apiError *GitHubAPIError

	if errors.As(err, &apiError) {
		t.Fatal("Une erreur réseau ne doit pas être une erreur HTTP")
	}

	t.Log("Erreur réseau correctement détectée")
	t.Log("Erreur originale conservée")
	t.Log("Distinction entre erreur réseau et HTTP réussie")
}

func TestGitHubTimeout(t *testing.T) {
	originalClient := githubClient

	timeoutError := &timeoutMockError{}

	githubClient = &http.Client{
		Transport: &networkErrorTransport{
			Err: timeoutError,
		},
		Timeout: 10 * time.Second,
	}

	t.Cleanup(func() {
		githubClient = originalClient
	})

	var repository models.Repository

	err := fetchGitHub(
		"/repos/OWASP/TestRepository",
		&repository,
	)

	if err == nil {
		t.Fatal("Une erreur de délai dépassé était attendue")
	}

	var detectedTimeout interface {
		Timeout() bool
	}

	if !errors.As(err, &detectedTimeout) {
		t.Fatalf("Type d'erreur incorrect : %v", err)
	}

	if !detectedTimeout.Timeout() {
		t.Fatal("Le délai dépassé n'a pas été reconnu")
	}

	if !errors.Is(err, timeoutError) {
		t.Fatal("L'erreur originale n'a pas été conservée")
	}

	t.Log("Délai dépassé correctement détecté")
	t.Log("Erreur originale conservée")
	t.Log("Gestion du timeout réussie")
}

type timeoutMockError struct{}

func (e *timeoutMockError) Error() string {
	return "délai de réponse dépassé"
}

func (e *timeoutMockError) Timeout() bool {
	return true
}

type invalidJSONTransport struct{}

func (m *invalidJSONTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	return &http.Response{
		StatusCode: http.StatusOK,
		Header:     make(http.Header),
		Body:       io.NopCloser(strings.NewReader(`{"name": invalid}`)),
		Request:    req,
	}, nil
}

func TestGitHubInvalidJSON(t *testing.T) {
	originalClient := githubClient

	githubClient = &http.Client{
		Transport: &invalidJSONTransport{},
		Timeout:   10 * time.Second,
	}

	t.Cleanup(func() {
		githubClient = originalClient
	})

	var repository models.Repository

	err := fetchGitHub(
		"/repos/OWASP/TestRepository",
		&repository,
	)

	if err == nil {
		t.Fatal("Une erreur de décodage JSON était attendue")
	}

	if !strings.Contains(err.Error(), "erreur de décodage JSON") {
		t.Fatalf("Message d'erreur incorrect : %v", err)
	}

	var apiError *GitHubAPIError

	if errors.As(err, &apiError) {
		t.Fatal("Une erreur JSON ne doit pas être une erreur HTTP")
	}

	t.Log("Réponse JSON invalide correctement détectée")
	t.Log("Erreur de décodage correctement signalée")
	t.Log("Distinction entre erreur JSON et HTTP réussie")
}
