package main

import (
	"bytes"
	"errors"
	"html/template"
	"log"
	"net/http"
	"sort"
	"strconv"
	"strings"

	"github.com/MymyBelles/Cyber_Repo/models"
	"github.com/MymyBelles/Cyber_Repo/services"
)

type CatalogueData struct {
	Repositories []models.Repository
}

type DetailData struct {
	Repository models.Repository
	Languages  map[string]int
}

type SearchData struct {
	Query              string
	Repositories       []models.Repository
	TotalRepositories  int
	Filters            services.RepositoryFilters
	AvailableLanguages []string
}

func getAvailableLanguages(
	repositories []models.Repository,
) []string {

	uniqueLanguages := make(map[string]bool)

	for _, repository := range repositories {

		language := strings.TrimSpace(repository.Language)

		if language != "" {
			uniqueLanguages[language] = true
		}
	}

	languages := make([]string, 0)

	for language := range uniqueLanguages {
		languages = append(languages, language)
	}

	sort.Strings(languages)

	return languages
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

	http.HandleFunc("GET /projet/{owner}/{repo}", func(w http.ResponseWriter, r *http.Request) {
		owner := r.PathValue("owner")
		repo := r.PathValue("repo")

		repository, err := services.GetRepository(owner, repo)

		if err != nil {
			log.Println("Erreur de récupération du projet :", err)

			var apiError *services.GitHubAPIError

			if errors.As(err, &apiError) &&
				apiError.StatusCode == http.StatusNotFound {

				http.Error(
					w,
					"Projet introuvable.",
					http.StatusNotFound,
				)

				return
			}

			http.Error(
				w,
				"Le projet est temporairement indisponible.",
				http.StatusServiceUnavailable,
			)

			return
		}

		languages, err := services.GetLanguages(owner, repo)

		if err != nil {
			log.Println("Erreur de récupération des langages :", err)

			http.Error(
				w,
				"Les langages du projet sont temporairement indisponibles.",
				http.StatusServiceUnavailable,
			)

			return
		}

		data := DetailData{
			Repository: repository,
			Languages:  languages,
		}

		var buffer bytes.Buffer

		err = templates.ExecuteTemplate(&buffer, "detail", data)

		if err != nil {
			log.Println("Erreur de rendu du projet :", err)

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

	http.HandleFunc("GET /recherche", func(w http.ResponseWriter, r *http.Request) {

		query := strings.TrimSpace(r.URL.Query().Get("q"))

		language := strings.TrimSpace(
			r.URL.Query().Get("language"),
		)

		starsValue := r.URL.Query().Get("stars")

		minStars, err := strconv.Atoi(starsValue)

		if err != nil || minStars < 0 {
			minStars = 0
		}

		status := r.URL.Query().Get("status")

		if status != "active" && status != "archived" {
			status = ""
		}

		filters := services.RepositoryFilters{
			Language: language,
			MinStars: minStars,
			Status:   status,
		}

		repositories, err := services.GetCachedRepositories("OWASP")

		if err != nil {
			log.Println("Erreur de récupération des dépôts :", err)

			http.Error(
				w,
				"La recherche est temporairement indisponible.",
				http.StatusServiceUnavailable,
			)

			return
		}

		results := services.SearchRepositories(
			repositories,
			query,
		)

		results = services.FilterRepositories(
			results,
			filters,
		)

		data := SearchData{
			Query:              query,
			Repositories:       results,
			TotalRepositories:  len(repositories),
			Filters:            filters,
			AvailableLanguages: getAvailableLanguages(repositories),
		}

		var buffer bytes.Buffer

		err = templates.ExecuteTemplate(&buffer, "search", data)

		if err != nil {
			log.Println("Erreur de rendu de la recherche :", err)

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
