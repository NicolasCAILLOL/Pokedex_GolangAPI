package controllers

import (
	"net/http"
	"pokemon-tracker/helper"
	"pokemon-tracker/services"
)

// DisplayHome affiche la page d'accueil avec la liste des régions
func DisplayHome(w http.ResponseWriter, r *http.Request) {
	// Récupérer toutes les régions disponibles
	regions := services.GetAllRegions()
	
	// Afficher le template d'accueil avec les régions
	helper.RenderTemplate(w, r, "home", regions)
}
