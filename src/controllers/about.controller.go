package controllers

import (
	"net/http"
	"pokemon-tracker/helper"
)

// DisplayAbout affiche la page À propos avec la FAQ du projet
func DisplayAbout(w http.ResponseWriter, r *http.Request) {
	helper.RenderTemplate(w, r, "about", nil)
}
