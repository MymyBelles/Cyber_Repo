package main

import (
	"bytes"
	"html/template"
	"log"
	"net/http"

	"github.com/MymyBelles/Cyber_Repo/models"
	"github.com/MymyBelles/Cyber_Repo/services"
)

type CatalogueData struct {
	Repositories []models.Repository
}

func main() {
	templates, err := template.ParseGlob("templates/*.html")

	if err != nil {
		log.Fatal("Erreur de chargement des templates : ", err)
	}

	http.HandleFunc("GET /{$}", func(w http.ResponseWriter, r *http.Request) {
		var buffer bytes.Buffer

		err := templates.ExecuteTemplate(&buffer, "index", nil)

		if err != nil {
			log.Println("Erreur de rendu de l'accueil :", err)
			http.Error(w, "Erreur interne du serveur", http.StatusInternalServerError)
			return
		}

		w.Header().Set("Content-Type", "text/html; charset=utf-8")

		buffer.WriteTo(w)
	})

	http.HandleFunc("GET /catalogue", func(w http.ResponseWriter, r *http.Request) {
		repositories, err := services.GetCachedRepositories("OWASP")

		if err != nil {
			log.Println("Erreur de récupération des dépôts :", err)

			http.Error(
				w,
				"Le catalogue est temporairement indisponible.",
				http.StatusServiceUnavailable,
			)

			return
		}

		data := CatalogueData{
			Repositories: repositories,
		}

		var buffer bytes.Buffer

		err = templates.ExecuteTemplate(&buffer, "catalogue", data)

		if err != nil {
			log.Println("Erreur de rendu du catalogue :", err)

			http.Error(
				w,
				"Erreur interne du serveur",
				http.StatusInternalServerError,
			)

			return
		}

		w.Header().Set("Content-Type", "text/html; charset=utf-8")

		buffer.WriteTo(w)
	})

	log.Println("CyberRepo disponible sur http://127.0.0.1:8080")

	log.Fatal(http.ListenAndServe("127.0.0.1:8080", nil))
}
