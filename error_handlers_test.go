package main

import (
	"html/template"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"
)

func TestRenderError(t *testing.T) {

	templates, err := template.ParseGlob("templates/*.html")

	if err != nil {
		t.Fatal("Erreur de chargement des templates :", err)
	}

	tests := []struct {
		status int
		title  string
	}{
		{400, "Requête invalide"},
		{403, "Accès interdit"},
		{404, "Page introuvable"},
		{405, "Méthode non autorisée"},
		{500, "Erreur interne du serveur"},
		{503, "Service temporairement indisponible"},
	}

	for _, test := range tests {

		t.Run(strconv.Itoa(test.status), func(t *testing.T) {

			response := httptest.NewRecorder()

			renderError(
				response,
				templates,
				test.status,
				"Message de test.",
			)

			if response.Code != test.status {
				t.Errorf(
					"Code attendu %d, obtenu %d",
					test.status,
					response.Code,
				)
			}

			if !strings.HasPrefix(
				response.Header().Get("Content-Type"),
				"text/html",
			) {
				t.Error("La réponse doit être en HTML.")
			}

			body := response.Body.String()

			expectedContents := []string{
				"SYSTEM STATUS // ERROR",
				strconv.Itoa(test.status),
				test.title,
				"Message de test.",
				"CyberRepo",
			}

			for _, content := range expectedContents {

				if !strings.Contains(body, content) {
					t.Errorf(
						"Contenu manquant : %s",
						content,
					)
				}
			}
		})
	}
}

func TestWithRouteErrors(t *testing.T) {

	templates, err := template.ParseGlob("templates/*.html")

	if err != nil {
		t.Fatal("Erreur de chargement des templates :", err)
	}

	mux := http.NewServeMux()

	mux.HandleFunc("GET /{$}", func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte("Accueil"))
	})

	mux.HandleFunc("GET /catalogue", func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte("Catalogue"))
	})

	mux.HandleFunc("GET /projet/{owner}/{repo}", func(w http.ResponseWriter, r *http.Request) {

		w.Write([]byte(
			r.PathValue("owner") + "/" + r.PathValue("repo"),
		))
	})

	mux.HandleFunc("POST /favoris/ajouter", func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, "/favoris", http.StatusSeeOther)
	})

	mux.HandleFunc("GET /projet-introuvable", func(w http.ResponseWriter, r *http.Request) {

		renderError(
			w,
			templates,
			http.StatusNotFound,
			"Projet introuvable.",
		)
	})

	handler := withRouteErrors(mux, templates)

	tests := []struct {
		name       string
		method     string
		path       string
		status     int
		content    string
		customPage bool
		allow      string
		location   string
	}{
		{
			name:    "accueil valide",
			method:  http.MethodGet,
			path:    "/",
			status:  200,
			content: "Accueil",
		},
		{
			name:    "catalogue valide",
			method:  http.MethodGet,
			path:    "/catalogue",
			status:  200,
			content: "Catalogue",
		},
		{
			name:    "parametres dynamiques",
			method:  http.MethodGet,
			path:    "/projet/OWASP/EnDe",
			status:  200,
			content: "OWASP/EnDe",
		},
		{
			name:       "route inexistante",
			method:     http.MethodGet,
			path:       "/page-inconnue",
			status:     404,
			content:    "Page introuvable",
			customPage: true,
		},
		{
			name:       "methode interdite",
			method:     http.MethodGet,
			path:       "/favoris/ajouter",
			status:     405,
			content:    "Méthode non autorisée",
			customPage: true,
			allow:      "POST",
		},
		{
			name:     "redirection favoris",
			method:   http.MethodPost,
			path:     "/favoris/ajouter",
			status:   303,
			location: "/favoris",
		},
		{
			name:       "erreur produite par une route",
			method:     http.MethodGet,
			path:       "/projet-introuvable",
			status:     404,
			content:    "Projet introuvable.",
			customPage: true,
		},
	}

	for _, test := range tests {

		t.Run(test.name, func(t *testing.T) {

			request := httptest.NewRequest(
				test.method,
				test.path,
				nil,
			)

			response := httptest.NewRecorder()

			handler.ServeHTTP(response, request)

			if response.Code != test.status {
				t.Errorf(
					"Code attendu %d, obtenu %d",
					test.status,
					response.Code,
				)
			}

			if test.content != "" &&
				!strings.Contains(response.Body.String(), test.content) {

				t.Errorf(
					"Contenu manquant : %s",
					test.content,
				)
			}

			if test.customPage {

				if !strings.Contains(
					response.Body.String(),
					"SYSTEM STATUS // ERROR",
				) {
					t.Error("Page d'erreur personnalisée absente.")
				}

				if !strings.HasPrefix(
					response.Header().Get("Content-Type"),
					"text/html",
				) {
					t.Error("Réponse HTML attendue.")
				}
			}

			if test.allow != "" &&
				response.Header().Get("Allow") != test.allow {

				t.Error("En-tête Allow incorrect.")
			}

			if test.location != "" &&
				response.Header().Get("Location") != test.location {

				t.Error("Redirection incorrecte.")
			}
		})
	}
}
