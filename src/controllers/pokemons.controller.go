package controllers

import (
	"fmt"
	"net/http"
	"pokemon-tracker/helper"
	"pokemon-tracker/services"
	"strconv"
	"strings"
)

// PokedexPageData contient toutes les données pour afficher le Pokédex d'une région
type PokedexPageData struct {
	Region         *services.Region
	Pokemons       []services.PokemonCard
	Offset         int
	Limit          int
	Total          int
	HasPrevious    bool
	HasNext        bool
	PreviousOffset int
	NextOffset     int
	CurrentPage    int
	TotalPages     int
	SearchQuery    string
	TypeFilter     string
	MinHP          int
	MinAttack      int
	MinDefense     int
}

// DisplayPokedex affiche le Pokédex d'une région avec pagination et filtres
func DisplayPokedex(w http.ResponseWriter, r *http.Request) {
	// Récupérer l'ID de la région depuis l'URL
	regionID := r.URL.Query().Get("region")
	if regionID == "" {
		http.Error(w, "Région non spécifiée", http.StatusBadRequest)
		return
	}

	// Récupérer la région
	region := services.GetRegionByID(regionID)
	if region == nil {
		http.Error(w, "Région non trouvée", http.StatusNotFound)
		return
	}

	// Récupérer les paramètres de pagination
	offsetStr := r.URL.Query().Get("offset")
	limitStr := r.URL.Query().Get("limit")
	
	offset := 0
	limit := 20 // Par défaut 20 Pokémons par page

	if offsetStr != "" {
		offset, _ = strconv.Atoi(offsetStr)
	}
	if limitStr != "" {
		limit, _ = strconv.Atoi(limitStr)
	}

	// Récupérer les paramètres de recherche et filtres
	searchQuery := strings.ToLower(strings.TrimSpace(r.URL.Query().Get("search")))
	typeFilter := strings.ToLower(strings.TrimSpace(r.URL.Query().Get("type")))
	minHPStr := r.URL.Query().Get("min_hp")
	minAttackStr := r.URL.Query().Get("min_attack")
	minDefenseStr := r.URL.Query().Get("min_defense")

	minHP := 0
	minAttack := 0
	minDefense := 0

	if minHPStr != "" {
		minHP, _ = strconv.Atoi(minHPStr)
	}
	if minAttackStr != "" {
		minAttack, _ = strconv.Atoi(minAttackStr)
	}
	if minDefenseStr != "" {
		minDefense, _ = strconv.Atoi(minDefenseStr)
	}

	// Récupérer tous les Pokémons de la région
	pokedex, statusCode, err := services.GetPokemonsByRegion(region.PokedexID, 0, 9999)
	if statusCode != http.StatusOK || err != nil {
		http.Error(
			w,
			fmt.Sprintf("Erreur lors de la récupération du Pokédex - Code: %d, Erreur: %v", statusCode, err),
			statusCode,
		)
		return
	}

	// Convertir les entrées en cartes
	allPokemons := services.ConvertPokedexEntriesToCards(pokedex.PokemonEntries)

	// Appliquer la recherche
	if searchQuery != "" {
		allPokemons = services.SearchPokemonsByName(allPokemons, searchQuery)
	}

	// Appliquer le filtre par type
	if typeFilter != "" && typeFilter != "all" {
		allPokemons = services.FilterPokemonsByType(allPokemons, typeFilter)
	}

	// Appliquer les filtres de stats
	if minHP > 0 || minAttack > 0 || minDefense > 0 {
		allPokemons = services.FilterPokemonsByStats(allPokemons, minHP, minAttack, minDefense)
	}

	// Total après filtres
	total := len(allPokemons)

	// Appliquer la pagination
	paginatedPokemons := services.PaginatePokemons(allPokemons, offset, limit)

	// Calculer les informations de pagination
	hasPrevious := offset > 0
	hasNext := offset+limit < total
	previousOffset := offset - limit
	if previousOffset < 0 {
		previousOffset = 0
	}
	nextOffset := offset + limit

	currentPage := (offset / limit) + 1
	totalPages := (total + limit - 1) / limit

	// Préparer les données pour le template
	pageData := PokedexPageData{
		Region:         region,
		Pokemons:       paginatedPokemons,
		Offset:         offset,
		Limit:          limit,
		Total:          total,
		HasPrevious:    hasPrevious,
		HasNext:        hasNext,
		PreviousOffset: previousOffset,
		NextOffset:     nextOffset,
		CurrentPage:    currentPage,
		TotalPages:     totalPages,
		SearchQuery:    searchQuery,
		TypeFilter:     typeFilter,
		MinHP:          minHP,
		MinAttack:      minAttack,
		MinDefense:     minDefense,
	}

	// Afficher le template
	helper.RenderTemplate(w, r, "pokedex", pageData)
}

// PokemonDetailPageData contient toutes les données pour afficher les détails d'un Pokémon
type PokemonDetailPageData struct {
	Pokemon    *services.PokemonFull
	IsFavorite bool
}

// DisplayPokemonDetail affiche les détails complets d'un Pokémon
func DisplayPokemonDetail(w http.ResponseWriter, r *http.Request) {
	// Récupérer l'ID du Pokémon depuis l'URL
	pokemonID := r.URL.Query().Get("id")
	if pokemonID == "" {
		http.Error(w, "ID du Pokémon non spécifié", http.StatusBadRequest)
		return
	}

	// Récupérer les détails complets du Pokémon
	pokemon, statusCode, err := services.GetPokemonFullDetails(pokemonID)
	if statusCode != http.StatusOK || err != nil {
		http.Error(
			w,
			fmt.Sprintf("Erreur lors de la récupération du Pokémon - Code: %d, Erreur: %v", statusCode, err),
			statusCode,
		)
		return
	}

	// Vérifier si le Pokémon est dans les favoris
	id, _ := strconv.Atoi(pokemonID)
	isFavorite := services.IsFavorite(id)

	// Préparer les données pour le template
	pageData := PokemonDetailPageData{
		Pokemon:    pokemon,
		IsFavorite: isFavorite,
	}

	// Afficher le template
	helper.RenderTemplate(w, r, "pokemon_detail", pageData)
}
