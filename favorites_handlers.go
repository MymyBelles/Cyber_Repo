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

	http.HandleFunc("GET /favoris", func(w http.ResponseWriter, r *http.Request) {

		favorites, err := store.List()

		if err != nil {
			log.Println("Erreur de lecture des favoris :", err)

			http.Error(
				w,
				"Les favoris sont temporairement indisponibles.",
				http.StatusInternalServerError,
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

			http.Error(
				w,
				"Erreur interne du serveur",
				http.StatusInternalServerError,
			)

			return
		}

		w.Header().Set(
			"Content-Type",
			"text/html; charset=utf-8",
		)

		buffer.WriteTo(w)
	})

	http.Handle("POST /favoris/ajouter", protection.Handler(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {

		r.Body = http.MaxBytesReader(w, r.Body, 4096)

		if err := r.ParseForm(); err != nil {
			http.Error(w, "Formulaire invalide.", http.StatusBadRequest)
			return
		}

		id, err := strconv.ParseInt(
			r.PostForm.Get("id"),
			10,
			64,
		)

		if err != nil || id <= 0 {
			http.Error(
				w,
				"Identifiant invalide.",
				http.StatusBadRequest,
			)

			return
		}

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

		for _, repository := range repositories {

			if repository.ID == id {

				err = store.Add(repository)

				if err != nil {
					log.Println("Erreur d'ajout du favori :", err)

					http.Error(
						w,
						"Impossible d'ajouter le favori.",
						http.StatusInternalServerError,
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

		http.Error(
			w,
			"Projet introuvable.",
			http.StatusNotFound,
		)
	})))

	http.Handle("POST /favoris/supprimer", protection.Handler(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {

		r.Body = http.MaxBytesReader(w, r.Body, 4096)

		if err := r.ParseForm(); err != nil {
			http.Error(w, "Formulaire invalide.", http.StatusBadRequest)
			return
		}

		id, err := strconv.ParseInt(
			r.PostForm.Get("id"),
			10,
			64,
		)

		if err != nil || id <= 0 {

			http.Error(
				w,
				"Identifiant invalide.",
				http.StatusBadRequest,
			)

			return
		}

		err = store.Remove(id)

		if err != nil {
			log.Println("Erreur de suppression du favori :", err)

			http.Error(
				w,
				"Impossible de supprimer le favori.",
				http.StatusInternalServerError,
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
