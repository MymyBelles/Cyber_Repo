package main

import (
	"bytes"
	"html/template"
	"strings"
	"testing"
)

func TestAboutTemplate(t *testing.T) {

	templates, err := template.ParseGlob("templates/*.html")

	if err != nil {
		t.Fatal("Erreur de chargement des templates :", err)
	}

	var buffer bytes.Buffer

	err = templates.ExecuteTemplate(&buffer, "about", nil)

	if err != nil {
		t.Fatal("Erreur de rendu de la page à propos :", err)
	}

	body := buffer.String()

	tests := []struct {
		name    string
		content string
	}{
		{"Titre de la page", "Derrière CyberRepo"},
		{"Presentation du projet", "Présentation du projet"},
		{"Formation", "Bachelor 1 informatique"},
		{"Source des donnees", "GitHub REST API"},
		{"FT1", "FT1 — Recherche"},
		{"FT2", "FT2 — Filtres cumulables"},
		{"FT3", "FT3 — Pagination"},
		{"FT4", "FT4 — Favoris persistants"},
		{"FAQ", `class="about-faq"`},
		{"Question 1", "Quelle a été votre principale difficulté"},
		{"Question 2", "De quelle fonctionnalité êtes-vous le plus"},
		{"Question 3", "Qu'avez-vous appris sur les API et sur Go"},
		{"Question 4", "Que feriez-vous différemment"},
		{"Ressources", "Ressources et liens utiles"},
		{"Navigation", `href="/a-propos"`},
		{"Footer", "Projet DataDex - Bachelor 1 - Ynov"},
	}

	for _, test := range tests {

		t.Run(test.name, func(t *testing.T) {

			if !strings.Contains(body, test.content) {
				t.Errorf(
					"Contenu manquant : %s",
					test.content,
				)
			}
		})
	}

	t.Run("Quatre questions deroulantes", func(t *testing.T) {

		count := strings.Count(body, `<details class="faq-item">`)

		if count != 4 {
			t.Errorf(
				"4 questions attendues, %d obtenues",
				count,
			)
		}
	})

	t.Run("Quatre reponses", func(t *testing.T) {

		count := strings.Count(body, `class="faq-answer"`)

		if count != 4 {
			t.Errorf(
				"4 réponses attendues, %d obtenues",
				count,
			)
		}
	})

	t.Run("Absence de JavaScript", func(t *testing.T) {

		if strings.Contains(strings.ToLower(body), "<script") {
			t.Error("La page ne doit pas contenir de script JavaScript.")
		}
	})
}
