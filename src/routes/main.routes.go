package routes

import (
	"fmt"
	"net/http"
	"pokemon-tracker/controllers"
	"pokemon-tracker/helper"
)

// MainRouter initialise et retourne le routeur principal de l'application
func MainRouter() *http.ServeMux {
	// Création du routeur principal
	mainRouter := http.NewServeMux()
	
	// Page d'accueil - Carte des régions
	mainRouter.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/" {
			controllers.DisplayHome(w, r)
		} else {
			// Page 404 pour les routes non trouvées
			w.WriteHeader(http.StatusNotFound)
			helper.RenderTemplate(w, r, "404", nil)
		}
	})
	mainRouter.HandleFunc("/pokedex", controllers.DisplayPokedex)
	mainRouter.HandleFunc("/pokemon", controllers.DisplayPokemonDetail)
	mainRouter.HandleFunc("/favorites", controllers.DisplayFavorites)
	mainRouter.HandleFunc("/about", controllers.DisplayAbout)
	// Toggle favori (ajouter/retirer)
	mainRouter.HandleFunc("/favorite/toggle", controllers.ToggleFavorite)
	// Servir les fichiers CSS, images, etc.
	fileServerHandler := http.FileServer(http.Dir("./../assets"))
	mainRouter.Handle("/static/", http.StripPrefix("/static/", fileServerHandler))

	fmt.Println("Routes - Configuration terminée")
	return mainRouter
}
