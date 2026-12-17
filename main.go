package main

import (
	"bytes"
	"html/template"
	"log"
	"net/http"
)

func main() {
	templates, err := template.ParseGlob("templates/*.html")
	if err != nil {
		log.Fatal("Erreur de chargement des templates : ", err)
	}

	http.HandleFunc("GET /{$}", func(w http.ResponseWriter, r *http.Request) {
		var buffer bytes.Buffer

		err := templates.ExecuteTemplate(&buffer, "index", nil)
		if err != nil {
			log.Println("Erreur de rendu du template : ", err)
			http.Error(w, "Erreur interne du serveur", http.StatusInternalServerError)
			return
		}

		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		buffer.WriteTo(w)
	})

	log.Println("CyberRepo est disponible sur http://localhost:8080")

	log.Fatal(http.ListenAndServe("127.0.0.1:8080", nil))
}
