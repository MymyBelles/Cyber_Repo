package main

import (
	"html/template"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestFavoritesRoutes(t *testing.T) {

	previousMux := http.DefaultServeMux

	http.DefaultServeMux = http.NewServeMux()

	t.Cleanup(func() {
		http.DefaultServeMux = previousMux
	})

	// Chargement des véritables templates HTML.
	templates, err := template.ParseGlob("templates/*.html")

	if err != nil {
		t.Fatal("Erreur de chargement des templates :", err)
	}

	registerFavoritesRoutes(templates)

	routes := []string{
		"/favoris/ajouter",
		"/favoris/supprimer",
	}

	tests := []struct {
		name      string
		method    string
		body      string
		origin    string
		fetchSite string
		expected  int
	}{
		{
			name:      "requete intersite interdite",
			method:    http.MethodPost,
			body:      "id=123",
			fetchSite: "cross-site",
			expected:  http.StatusForbidden,
		},
		{
			name:     "origine externe interdite",
			method:   http.MethodPost,
			body:     "id=123",
			origin:   "https://example.org",
			expected: http.StatusForbidden,
		},
		{
			name:      "identifiant invalide",
			method:    http.MethodPost,
			body:      "id=abc",
			fetchSite: "same-origin",
			expected:  http.StatusBadRequest,
		},
		{
			name:     "identifiant nul",
			method:   http.MethodPost,
			body:     "id=0",
			expected: http.StatusBadRequest,
		},
		{
			name:     "identifiant absent",
			method:   http.MethodPost,
			body:     "",
			expected: http.StatusBadRequest,
		},
		{
			name:     "formulaire trop volumineux",
			method:   http.MethodPost,
			body:     "id=" + strings.Repeat("1", 5000),
			expected: http.StatusBadRequest,
		},
		{
			name:     "methode GET interdite",
			method:   http.MethodGet,
			expected: http.StatusMethodNotAllowed,
		},
	}

	for _, route := range routes {

		for _, test := range tests {

			t.Run(route+"/"+test.name, func(t *testing.T) {

				request := httptest.NewRequest(
					test.method,
					"http://localhost:8080"+route,
					strings.NewReader(test.body),
				)

				request.Header.Set(
					"Content-Type",
					"application/x-www-form-urlencoded",
				)

				if test.origin != "" {
					request.Header.Set("Origin", test.origin)
				}

				if test.fetchSite != "" {
					request.Header.Set(
						"Sec-Fetch-Site",
						test.fetchSite,
					)
				}

				response := httptest.NewRecorder()

				http.DefaultServeMux.ServeHTTP(
					response,
					request,
				)

				// Vérification du code HTTP.
				if response.Code != test.expected {

					t.Errorf(
						"Route %s : code attendu %d, obtenu %d",
						route,
						test.expected,
						response.Code,
					)
				}

				// Vérification des pages d'erreur personnalisées.
				if test.expected == http.StatusBadRequest ||
					test.expected == http.StatusForbidden {

					contentType := response.Header().Get("Content-Type")

					if !strings.HasPrefix(contentType, "text/html") {
						t.Errorf(
							"Réponse HTML attendue, obtenu : %s",
							contentType,
						)
					}

					if !strings.Contains(
						response.Body.String(),
						"SYSTEM STATUS // ERROR",
					) {
						t.Error("La page d'erreur personnalisée est absente.")
					}
				}
			})
		}
	}
}
