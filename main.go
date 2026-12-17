package main

import (
	"fmt"
	"log"
	"net/http"
)

func main() {
	http.HandleFunc("GET /{$}", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprintln(w, "Bienvenue sur CyberRepo !")
	})

	log.Println("CyberRepo est disponible sur http://localhost:8080")

	log.Fatal(http.ListenAndServe("127.0.0.1:8080", nil))
}
