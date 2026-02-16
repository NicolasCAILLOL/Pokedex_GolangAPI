package controllers

import (
	"fmt"
	"net/http"
	"pokemon-tracker/helper"
	"pokemon-tracker/services"
	"strconv"
)

// DisplayFavorites affiche la liste des Pokémons favoris
func DisplayFavorites(w http.ResponseWriter, r *http.Request) {
	// Charger les favoris depuis le fichier JSON
	favorites, err := services.LoadFavorites()
	if err != nil {
		http.Error(
			w,
			fmt.Sprintf("Erreur lors du chargement des favoris - %v", err),
			http.StatusInternalServerError,
		)
		return
	}

	// Récupérer les détails complets de chaque Pokémon favori
	pokemonCards := make([]services.PokemonCard, 0)

	for _, fav := range favorites {
		// Récupérer les détails du Pokémon
		pokemon, statusCode, err := services.GetPokemonDetail(strconv.Itoa(fav.ID))
		if statusCode != 200 || err != nil {
			continue // Ignorer les erreurs et passer au suivant
		}

		// Extraire les types
		types := make([]string, 0)
		typeColors := make([]string, 0)
		for _, t := range pokemon.Types {
			types = append(types, services.GetFrenchTypeName(t.Type.Name))
			typeColors = append(typeColors, services.GetTypeColor(t.Type.Name))
		}

		// Image
		image := pokemon.Sprites.Other.OfficialArtwork.FrontDefault
		if image == "" {
			image = pokemon.Sprites.FrontDefault
		}

		card := services.PokemonCard{
			ID:          pokemon.ID,
			Name:        pokemon.Name,
			DisplayName: services.CapitalizeFirst(pokemon.Name),
			Image:       image,
			Types:       types,
			TypeColors:  typeColors,
		}

		pokemonCards = append(pokemonCards, card)
	}

	// Afficher le template des favoris
	helper.RenderTemplate(w, r, "favorites", pokemonCards)
}

// ToggleFavorite ajoute ou retire un Pokémon des favoris
func ToggleFavorite(w http.ResponseWriter, r *http.Request) {
	// Vérifier que c'est une requête POST
	if r.Method != http.MethodPost {
		http.Error(w, "Méthode non autorisée", http.StatusMethodNotAllowed)
		return
	}

	// Récupérer l'ID et le nom du Pokémon
	pokemonIDStr := r.FormValue("pokemon_id")
	pokemonName := r.FormValue("pokemon_name")

	if pokemonIDStr == "" {
		http.Error(w, "ID du Pokémon manquant", http.StatusBadRequest)
		return
	}

	pokemonID, err := strconv.Atoi(pokemonIDStr)
	if err != nil {
		http.Error(w, "ID du Pokémon invalide", http.StatusBadRequest)
		return
	}

	// Vérifier si le Pokémon est déjà dans les favoris
	isFav := services.IsFavorite(pokemonID)

	if isFav {
		// Retirer des favoris
		err = services.RemoveFavorite(pokemonID)
	} else {
		// Ajouter aux favoris
		err = services.AddFavorite(pokemonID, pokemonName)
	}

	if err != nil {
		http.Error(
			w,
			fmt.Sprintf("Erreur lors de la gestion des favoris - %v", err),
			http.StatusInternalServerError,
		)
		return
	}

	// Récupérer l'URL de redirection (page précédente)
	referer := r.Header.Get("Referer")
	if referer == "" {
		referer = "/"
	}

	// Rediriger vers la page précédente
	http.Redirect(w, r, referer, http.StatusSeeOther)
}
