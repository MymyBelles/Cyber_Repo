package main

import (
	"bytes"
	"html/template"
	"log"
	"net/http"
)

type ErrorData struct {
	StatusCode int
	Title      string
	Message    string
}

func renderError(
	w http.ResponseWriter,
	templates *template.Template,
	statusCode int,
	message string,
) {

	data := ErrorData{
		StatusCode: statusCode,
		Message:    message,
	}

	switch statusCode {

	case http.StatusBadRequest:
		data.Title = "Requête invalide"

	case http.StatusForbidden:
		data.Title = "Accès interdit"

	case http.StatusNotFound:
		data.Title = "Page introuvable"

	case http.StatusMethodNotAllowed:
		data.Title = "Méthode non autorisée"

	case http.StatusInternalServerError:
		data.Title = "Erreur interne du serveur"

	case http.StatusServiceUnavailable:
		data.Title = "Service temporairement indisponible"

	default:
		data.Title = "Une erreur est survenue"
	}

	var buffer bytes.Buffer

	err := templates.ExecuteTemplate(
		&buffer,
		"error",
		data,
	)

	if err != nil {

		log.Println("Erreur de rendu de la page d'erreur :", err)

		http.Error(
			w,
			"Erreur interne du serveur.",
			http.StatusInternalServerError,
		)

		return
	}

	w.Header().Set(
		"Content-Type",
		"text/html; charset=utf-8",
	)

	w.WriteHeader(statusCode)

	buffer.WriteTo(w)
}

// Interception des erreurs générées par le routeur.
type routeErrorWriter struct {
	http.ResponseWriter
	statusCode int
}

func (w *routeErrorWriter) WriteHeader(statusCode int) {

	w.statusCode = statusCode

	if statusCode == http.StatusNotFound ||
		statusCode == http.StatusMethodNotAllowed {
		return
	}

	w.ResponseWriter.WriteHeader(statusCode)
}

func (w *routeErrorWriter) Write(data []byte) (int, error) {

	if w.statusCode == http.StatusNotFound ||
		w.statusCode == http.StatusMethodNotAllowed {

		return len(data), nil
	}

	return w.ResponseWriter.Write(data)
}

// Gestion des routes inexistantes et des méthodes interdites.
func withRouteErrors(
	mux *http.ServeMux,
	templates *template.Template,
) http.Handler {

	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {

		_, pattern := mux.Handler(r)

		// Une route valide existe : fonctionnement normal.
		if pattern != "" {
			mux.ServeHTTP(w, r)
			return
		}

		// Interception de la réponse automatique du routeur.
		writer := &routeErrorWriter{
			ResponseWriter: w,
		}

		mux.ServeHTTP(writer, r)

		switch writer.statusCode {

		case http.StatusNotFound:

			renderError(
				w,
				templates,
				http.StatusNotFound,
				"La page demandée n'existe pas ou n'est plus disponible.",
			)

		case http.StatusMethodNotAllowed:

			renderError(
				w,
				templates,
				http.StatusMethodNotAllowed,
				"Cette méthode HTTP n'est pas autorisée pour cette adresse.",
			)
		}
	})
}
