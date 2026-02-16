package services

import (
	"fmt"
	"strconv"
	"strings"
)

const baseURL = "https://pokeapi.co/api/v2"

// GetPokemonsByRegion récupère tous les Pokémons d'une région via son Pokédex
func GetPokemonsByRegion(pokedexID string, offset, limit int) (*PokedexResponse, int, error) {
	url := fmt.Sprintf("%s/pokedex/%s", baseURL, pokedexID)
	
	var pokedex PokedexResponse
	statusCode, err := MakeAPIRequest(url, &pokedex)
	if err != nil {
		return nil, statusCode, err
	}

	return &pokedex, statusCode, nil
}

func GetPokemonDetail(pokemonID string) (*PokemonDetail, int, error) {
	url := fmt.Sprintf("%s/pokemon/%s", baseURL, pokemonID)
	
	var pokemon PokemonDetail
	statusCode, err := MakeAPIRequest(url, &pokemon)
	if err != nil {
		return nil, statusCode, err
	}

	return &pokemon, statusCode, nil
}

func GetPokemonSpecies(pokemonID string) (*PokemonSpecies, int, error) {
	url := fmt.Sprintf("%s/pokemon-species/%s", baseURL, pokemonID)
	
	var species PokemonSpecies
	statusCode, err := MakeAPIRequest(url, &species)
	if err != nil {
		return nil, statusCode, err
	}

	return &species, statusCode, nil
}

func GetTypeDetail(typeName string) (*TypeDetail, int, error) {
	url := fmt.Sprintf("%s/type/%s", baseURL, typeName)
	
	var typeDetail TypeDetail
	statusCode, err := MakeAPIRequest(url, &typeDetail)
	if err != nil {
		return nil, statusCode, err
	}

	return &typeDetail, statusCode, nil
}

// ConvertPokedexEntriesToCards convertit les entrées du Pokédex en cartes affichables
func ConvertPokedexEntriesToCards(entries []PokedexEntry) []PokemonCard {
	cards := make([]PokemonCard, 0)

	for _, entry := range entries {
		// Extraire l'ID du Pokémon depuis l'URL
		parts := strings.Split(entry.PokemonSpecies.URL, "/")
		idStr := parts[len(parts)-2]
		id, err := strconv.Atoi(idStr)
		if err != nil {
			continue
		}

		// Récupérer les détails du Pokémon
		pokemon, statusCode, err := GetPokemonDetail(idStr)
		if statusCode != 200 || err != nil {
			continue
		}

		// Extraire les types
		types := make([]string, 0)
		typeColors := make([]string, 0)
		for _, t := range pokemon.Types {
			types = append(types, GetFrenchTypeName(t.Type.Name))
			typeColors = append(typeColors, GetTypeColor(t.Type.Name))
		}

		// Image par défaut
		image := pokemon.Sprites.Other.OfficialArtwork.FrontDefault
		if image == "" {
			image = pokemon.Sprites.FrontDefault
		}

		card := PokemonCard{
			ID:          id,
			Name:        pokemon.Name,
			DisplayName: CapitalizeFirst(pokemon.Name),
			Image:       image,
			Types:       types,
			TypeColors:  typeColors,
		}

		cards = append(cards, card)
	}

	return cards
}

// GetPokemonFullDetails récupère toutes les informations d'un Pokémon pour la page détails
func GetPokemonFullDetails(pokemonID string) (*PokemonFull, int, error) {
	// Récupérer les détails basiques
	pokemon, statusCode, err := GetPokemonDetail(pokemonID)
	if statusCode != 200 || err != nil {
		return nil, statusCode, err
	}

	// Récupérer les informations d'espèce
	species, statusCode, err := GetPokemonSpecies(pokemonID)
	if statusCode != 200 || err != nil {
		return nil, statusCode, err
	}

	// Extraire les types
	types := make([]string, 0)
	typeColors := make([]string, 0)
	for _, t := range pokemon.Types {
		types = append(types, GetFrenchTypeName(t.Type.Name))
		typeColors = append(typeColors, GetTypeColor(t.Type.Name))
	}

	// Extraire les statistiques
	var hp, attack, defense, specialAttack, specialDefense, speed int
	for _, stat := range pokemon.Stats {
		switch stat.Stat.Name {
		case "hp":
			hp = stat.BaseStat
		case "attack":
			attack = stat.BaseStat
		case "defense":
			defense = stat.BaseStat
		case "special-attack":
			specialAttack = stat.BaseStat
		case "special-defense":
			specialDefense = stat.BaseStat
		case "speed":
			speed = stat.BaseStat
		}
	}

	// Extraire les capacités
	abilities := make([]string, 0)
	for _, a := range pokemon.Abilities {
		abilities = append(abilities, CapitalizeFirst(strings.ReplaceAll(a.Ability.Name, "-", " ")))
	}

	// Extraire la description (en français si possible)
	description := "Aucune description disponible."
	for _, entry := range species.FlavorTextEntries {
		if entry.Language.Name == "fr" {
			description = strings.ReplaceAll(entry.FlavorText, "\n", " ")
			description = strings.ReplaceAll(description, "\f", " ")
			break
		}
	}
	// Fallback en anglais si pas de description française
	if description == "Aucune description disponible." {
		for _, entry := range species.FlavorTextEntries {
			if entry.Language.Name == "en" {
				description = strings.ReplaceAll(entry.FlavorText, "\n", " ")
				description = strings.ReplaceAll(description, "\f", " ")
				break
			}
		}
	}

	// Extraire la génération
	generation := "Inconnue"
	if len(species.Generation.Name) > 0 {
		genParts := strings.Split(species.Generation.Name, "-")
		if len(genParts) >= 2 {
			generation = strings.ToUpper(genParts[1])
		}
	}

	// Image
	image := pokemon.Sprites.Other.OfficialArtwork.FrontDefault
	if image == "" {
		image = pokemon.Sprites.FrontDefault
	}

	full := &PokemonFull{
		ID:             pokemon.ID,
		Name:           pokemon.Name,
		DisplayName:    CapitalizeFirst(pokemon.Name),
		Image:          image,
		Height:         pokemon.Height,
		Weight:         pokemon.Weight,
		Types:          types,
		TypeColors:     typeColors,
		HP:             hp,
		Attack:         attack,
		Defense:        defense,
		SpecialAttack:  specialAttack,
		SpecialDefense: specialDefense,
		Speed:          speed,
		Abilities:      abilities,
		Description:    description,
		IsLegendary:    species.IsLegendary,
		IsMythical:     species.IsMythical,
		Generation:     generation,
	}

	return full, 200, nil
}

// SearchPokemonsByName recherche des Pokémons par nom dans une liste
func SearchPokemonsByName(cards []PokemonCard, query string) []PokemonCard {
	query = strings.ToLower(strings.TrimSpace(query))
	if query == "" {
		return cards
	}

	results := make([]PokemonCard, 0)
	for _, card := range cards {
		if strings.Contains(strings.ToLower(card.Name), query) {
			results = append(results, card)
		}
	}
	return results
}

// FilterPokemonsByType filtre les Pokémons par type
func FilterPokemonsByType(cards []PokemonCard, typeFilter string) []PokemonCard {
	if typeFilter == "" || typeFilter == "all" {
		return cards
	}

	results := make([]PokemonCard, 0)
	for _, card := range cards {
		for _, t := range card.Types {
			if strings.ToLower(t) == strings.ToLower(typeFilter) {
				results = append(results, card)
				break
			}
		}
	}
	return results
}

// FilterPokemonsByStats filtre les Pokémons selon leurs statistiques
func FilterPokemonsByStats(cards []PokemonCard, minHP, minAttack, minDefense int) []PokemonCard {
	// Si aucun filtre n'est appliqué, retourner tout
	if minHP == 0 && minAttack == 0 && minDefense == 0 {
		return cards
	}

	results := make([]PokemonCard, 0)
	for _, card := range cards {
		// Récupérer les stats du Pokémon
		pokemon, statusCode, err := GetPokemonDetail(strconv.Itoa(card.ID))
		if statusCode != 200 || err != nil {
			continue
		}

		// Vérifier les stats
		var hp, attack, defense int
		for _, stat := range pokemon.Stats {
			switch stat.Stat.Name {
			case "hp":
				hp = stat.BaseStat
			case "attack":
				attack = stat.BaseStat
			case "defense":
				defense = stat.BaseStat
			}
		}

		// Appliquer les filtres
		if (minHP == 0 || hp >= minHP) &&
			(minAttack == 0 || attack >= minAttack) &&
			(minDefense == 0 || defense >= minDefense) {
			results = append(results, card)
		}
	}

	return results
}

// PaginatePokemons applique la pagination sur une liste de Pokémons
func PaginatePokemons(cards []PokemonCard, offset, limit int) []PokemonCard {
	total := len(cards)
	
	// Vérifier les bornes
	if offset >= total {
		return []PokemonCard{}
	}
	
	end := offset + limit
	if end > total {
		end = total
	}
	
	return cards[offset:end]
}
