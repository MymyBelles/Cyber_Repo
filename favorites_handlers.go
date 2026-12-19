package main

import (
	"bytes"
	"html/template"
	"log"
	"net/http"
	"strconv"

	"github.com/MymyBelles/Cyber_Repo/models"
	"github.com/MymyBelles/Cyber_Repo/services"
)

type FavoritesData struct {
	Repositories []models.Repository
}

func registerFavoritesRoutes(templates *template.Template) {

	store := services.NewFavoriteStore("data/favorites.json")

	protection := http.NewCrossOriginProtection()

	// Page d'erreur personnalisée pour les requêtes interdites.
	protection.SetDenyHandler(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {

		renderError(
			w,
			templates,
			http.StatusForbidden,
			"Cette requête a été bloquée pour des raisons de sécurité.",
		)
	}))

	// Affichage des favoris.
	http.HandleFunc("GET /favoris", func(w http.ResponseWriter, r *http.Request) {

		favorites, err := store.List()

		if err != nil {
			log.Println("Erreur de lecture des favoris :", err)

			renderError(
				w,
				templates,
				http.StatusInternalServerError,
				"Les favoris sont temporairement indisponibles.",
			)

			return
		}

		data := FavoritesData{
			Repositories: favorites,
		}

		var buffer bytes.Buffer

		err = templates.ExecuteTemplate(
			&buffer,
			"favorites",
			data,
		)

		if err != nil {
			log.Println("Erreur de rendu des favoris :", err)

			renderError(
				w,
				templates,
				http.StatusInternalServerError,
				"Impossible d'afficher la page des favoris.",
			)

			return
		}

		w.Header().Set(
			"Content-Type",
			"text/html; charset=utf-8",
		)

		buffer.WriteTo(w)
	})

	// Ajout d'un favori.
	http.Handle("POST /favoris/ajouter", protection.Handler(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {

		r.Body = http.MaxBytesReader(w, r.Body, 4096)

		if err := r.ParseForm(); err != nil {

			renderError(
				w,
				templates,
				http.StatusBadRequest,
				"Formulaire invalide.",
			)

			return
		}

		id, err := strconv.ParseInt(
			r.PostForm.Get("id"),
			10,
			64,
		)

		if err != nil || id <= 0 {

			renderError(
				w,
				templates,
				http.StatusBadRequest,
				"Identifiant invalide.",
			)

			return
		}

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

		for _, repository := range repositories {

			if repository.ID == id {

				err = store.Add(repository)

				if err != nil {
					log.Println("Erreur d'ajout du favori :", err)

					renderError(
						w,
						templates,
						http.StatusInternalServerError,
						"Impossible d'ajouter le favori.",
					)

					return
				}

				http.Redirect(
					w,
					r,
					"/favoris",
					http.StatusSeeOther,
				)

				return
			}
		}

		renderError(
			w,
			templates,
			http.StatusNotFound,
			"Le projet demandé est introuvable.",
		)
	})))

	// Suppression d'un favori.
	http.Handle("POST /favoris/supprimer", protection.Handler(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {

		r.Body = http.MaxBytesReader(w, r.Body, 4096)

		if err := r.ParseForm(); err != nil {

			renderError(
				w,
				templates,
				http.StatusBadRequest,
				"Formulaire invalide.",
			)

			return
		}

		id, err := strconv.ParseInt(
			r.PostForm.Get("id"),
			10,
			64,
		)

		if err != nil || id <= 0 {

			renderError(
				w,
				templates,
				http.StatusBadRequest,
				"Identifiant invalide.",
			)

			return
		}

		err = store.Remove(id)

		if err != nil {
			log.Println("Erreur de suppression du favori :", err)

			renderError(
				w,
				templates,
				http.StatusInternalServerError,
				"Impossible de supprimer le favori.",
			)

			return
		}

		http.Redirect(
			w,
			r,
			"/favoris",
			http.StatusSeeOther,
		)
	})))
}
