package main

import (
	"bytes"
	"errors"
	"html/template"
	"log"
	"net/http"
	"net/url"
	"sort"
	"strconv"
	"strings"

	"github.com/MymyBelles/Cyber_Repo/models"
	"github.com/MymyBelles/Cyber_Repo/services"
)

type PageData struct {
	services.PaginationResult

	SortMode    string
	FirstURL    string
	PreviousURL string
	NextURL     string
	LastURL     string
}

type CatalogueData struct {
	PageData
}

type DetailData struct {
	Repository models.Repository
	Languages  map[string]int
}

type SearchData struct {
	PageData

	Query              string
	TotalRepositories  int
	Filters            services.RepositoryFilters
	AvailableLanguages []string
}

// StatisticsData regroupe les statistiques générales,
// la répartition des langages et les projets populaires.
type StatisticsData struct {
	services.RepositoryStatistics

	LanguageDistribution services.LanguageStatistics
	TopRepositories      []services.RankedRepository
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

func getPaginationParameters(
	r *http.Request,
) (int, int) {

	page, err := strconv.Atoi(
		r.URL.Query().Get("page"),
	)

	if err != nil {
		page = 1
	}

	perPage, err := strconv.Atoi(
		r.URL.Query().Get("perPage"),
	)

	if err != nil {
		perPage = 20
	}

	return page, perPage
}

func buildPageData(
	result services.PaginationResult,
	path string,
	parameters url.Values,
) PageData {

	buildURL := func(page int) string {

		parameters.Set(
			"page",
			strconv.Itoa(page),
		)

		parameters.Set(
			"perPage",
			strconv.Itoa(result.PerPage),
		)

		return path + "?" + parameters.Encode()
	}

	data := PageData{
		PaginationResult: result,
		SortMode: services.NormalizeSortMode(
			parameters.Get("sort"),
		),
	}

	if result.TotalPages > 0 {

		data.FirstURL = buildURL(1)

		data.LastURL = buildURL(result.TotalPages)
	}

	if result.HasPrevious {
		data.PreviousURL = buildURL(result.PreviousPage)
	}

	if result.HasNext {
		data.NextURL = buildURL(result.NextPage)
	}

	return data
}

func main() {

	templates, err := template.ParseGlob("templates/*.html")

	if err != nil {
		log.Fatal("Erreur de chargement des templates : ", err)
	}

	// Page d'accueil
	http.HandleFunc("GET /{$}", func(w http.ResponseWriter, r *http.Request) {

		var buffer bytes.Buffer

		err := templates.ExecuteTemplate(&buffer, "index", nil)

		if err != nil {

			log.Println("Erreur de rendu de l'accueil :", err)

			renderError(
				w,
				templates,
				http.StatusInternalServerError,
				"Impossible d'afficher la page d'accueil.",
			)

			return
		}

		w.Header().Set("Content-Type", "text/html; charset=utf-8")

		buffer.WriteTo(w)
	})

	// Page catalogue
	http.HandleFunc("GET /catalogue", func(w http.ResponseWriter, r *http.Request) {

		repositories, err := services.GetCachedRepositories("OWASP")

		if err != nil {

			log.Println("Erreur de récupération des dépôts :", err)

			renderError(
				w,
				templates,
				http.StatusServiceUnavailable,
				"Le catalogue est temporairement indisponible.",
			)

			return
		}

		sortMode := services.NormalizeSortMode(
			r.URL.Query().Get("sort"),
		)

		results := services.SortRepositories(
			repositories,
			sortMode,
		)

		page, perPage := getPaginationParameters(r)

		pagination := services.PaginateRepositories(
			results,
			page,
			perPage,
		)

		parameters := url.Values{}

		parameters.Set("sort", sortMode)

		data := CatalogueData{
			PageData: buildPageData(
				pagination,
				"/catalogue",
				parameters,
			),
		}

		var buffer bytes.Buffer

		err = templates.ExecuteTemplate(
			&buffer,
			"catalogue",
			data,
		)

		if err != nil {

			log.Println("Erreur de rendu du catalogue :", err)

			renderError(
				w,
				templates,
				http.StatusInternalServerError,
				"Impossible d'afficher le catalogue.",
			)

			return
		}

		w.Header().Set("Content-Type", "text/html; charset=utf-8")

		buffer.WriteTo(w)
	})

	// Fiche détaillée d'un projet
	http.HandleFunc("GET /projet/{owner}/{repo}", func(w http.ResponseWriter, r *http.Request) {

		owner := r.PathValue("owner")
		repo := r.PathValue("repo")

		repository, err := services.GetRepository(owner, repo)

		if err != nil {

			log.Println("Erreur de récupération du projet :", err)

			var apiError *services.GitHubAPIError

			if errors.As(err, &apiError) &&
				apiError.StatusCode == http.StatusNotFound {

				renderError(
					w,
					templates,
					http.StatusNotFound,
					"Le projet demandé est introuvable ou n'est plus disponible.",
				)

				return
			}

			renderError(
				w,
				templates,
				http.StatusServiceUnavailable,
				"Le projet est temporairement indisponible.",
			)

			return
		}

		languages, err := services.GetLanguages(owner, repo)

		if err != nil {

			log.Println("Erreur de récupération des langages :", err)

			renderError(
				w,
				templates,
				http.StatusServiceUnavailable,
				"Les langages du projet sont temporairement indisponibles.",
			)

			return
		}

		data := DetailData{
			Repository: repository,
			Languages:  languages,
		}

		var buffer bytes.Buffer

		err = templates.ExecuteTemplate(
			&buffer,
			"detail",
			data,
		)

		if err != nil {

			log.Println("Erreur de rendu du projet :", err)

			renderError(
				w,
				templates,
				http.StatusInternalServerError,
				"Impossible d'afficher la fiche du projet.",
			)

			return
		}

		w.Header().Set("Content-Type", "text/html; charset=utf-8")

		buffer.WriteTo(w)
	})

	// Page de recherche
	http.HandleFunc("GET /recherche", func(w http.ResponseWriter, r *http.Request) {

		query := strings.TrimSpace(
			r.URL.Query().Get("q"),
		)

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

			renderError(
				w,
				templates,
				http.StatusServiceUnavailable,
				"La recherche est temporairement indisponible.",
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

		sortMode := services.NormalizeSortMode(
			r.URL.Query().Get("sort"),
		)

		results = services.SortRepositories(
			results,
			sortMode,
		)

		page, perPage := getPaginationParameters(r)

		pagination := services.PaginateRepositories(
			results,
			page,
			perPage,
		)

		parameters := url.Values{}

		parameters.Set("q", query)
		parameters.Set("language", language)
		parameters.Set("stars", strconv.Itoa(minStars))
		parameters.Set("status", status)
		parameters.Set("sort", sortMode)

		data := SearchData{
			PageData: buildPageData(
				pagination,
				"/recherche",
				parameters,
			),

			Query:              query,
			TotalRepositories:  len(repositories),
			Filters:            filters,
			AvailableLanguages: getAvailableLanguages(repositories),
		}

		var buffer bytes.Buffer

		err = templates.ExecuteTemplate(
			&buffer,
			"search",
			data,
		)

		if err != nil {

			log.Println("Erreur de rendu de la recherche :", err)

			renderError(
				w,
				templates,
				http.StatusInternalServerError,
				"Impossible d'afficher les résultats de recherche.",
			)

			return
		}

		w.Header().Set("Content-Type", "text/html; charset=utf-8")

		buffer.WriteTo(w)
	})

	http.HandleFunc("GET /statistiques", func(w http.ResponseWriter, r *http.Request) {

		repositories, err := services.GetCachedRepositories("OWASP")

		if err != nil {

			log.Println("Erreur de récupération des statistiques :", err)

			renderError(
				w,
				templates,
				http.StatusServiceUnavailable,
				"Les statistiques sont temporairement indisponibles.",
			)

			return
		}

		// Regroupement des statistiques FT6, FT7 et FT8.
		data := StatisticsData{

			RepositoryStatistics: services.CalculateRepositoryStatistics(
				repositories,
			),

			LanguageDistribution: services.CalculateLanguageStatistics(
				repositories,
			),

			TopRepositories: services.GetTopRepositories(
				repositories,
			),
		}

		var buffer bytes.Buffer

		err = templates.ExecuteTemplate(
			&buffer,
			"statistics",
			data,
		)

		if err != nil {

			log.Println("Erreur de rendu des statistiques :", err)

			renderError(
				w,
				templates,
				http.StatusInternalServerError,
				"Impossible d'afficher les statistiques.",
			)

			return
		}

		w.Header().Set("Content-Type", "text/html; charset=utf-8")

		buffer.WriteTo(w)
	})

	// Configuration des fichiers statiques
	http.Handle(
		"GET /static/",
		http.StripPrefix(
			"/static/",
			http.FileServer(http.Dir("static")),
		),
	)

	// Routes des favoris
	registerFavoritesRoutes(templates)

	// Page à propos
	http.HandleFunc("GET /a-propos", func(w http.ResponseWriter, r *http.Request) {

		var buffer bytes.Buffer

		err := templates.ExecuteTemplate(&buffer, "about", nil)

		if err != nil {
			log.Println("Erreur template about :", err)

			renderError(
				w,
				templates,
				http.StatusInternalServerError,
				"Impossible d'afficher la page à propos.",
			)

			return
		}

		w.Header().Set("Content-Type", "text/html; charset=utf-8")

		buffer.WriteTo(w)
	})

	// Démarrage du serveur
	log.Println("CyberRepo disponible sur http://127.0.0.1:8080")

	log.Fatal(http.ListenAndServe(
		"127.0.0.1:8080",
		withRouteErrors(http.DefaultServeMux, templates),
	))
}
