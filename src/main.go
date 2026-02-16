package main

import (
	"fmt"
	"net/http"
	"pokemon-tracker/helper"
	"pokemon-tracker/routes"
)

func main() {
	// Chargement des templates HTML
	helper.Load()

	// Chargement des routes du serveur
	serverRouter := routes.MainRouter()

	// Message d'information indiquant que le serveur est lancé
	fmt.Println("Serveur Pokémon Tracker lancé : http://localhost:8080")

	// Lancement du serveur HTTP sur le port 8080
	http.ListenAndServe("localhost:8080", serverRouter)
}
