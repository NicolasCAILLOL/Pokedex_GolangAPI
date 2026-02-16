package services

// GetAllRegions retourne la liste de toutes les régions Pokémon disponibles
func GetAllRegions() []Region {
	return []Region{
		{
			ID:          "kanto",
			Name:        "kanto",
			DisplayName: "Kanto",
			PokedexID:   "2", // Pokédex national de Kanto
			Description: "La région d'origine où tout a commencé ! Découvrez les 151 premiers Pokémon.",
		},
		{
			ID:          "johto",
			Name:        "johto",
			DisplayName: "Johto",
			PokedexID:   "7", // Pokédex Johto original
			Description: "La région voisine de Kanto avec 100 nouveaux Pokémon.",
		},
		{
			ID:          "hoenn",
			Name:        "hoenn",
			DisplayName: "Hoenn",
			PokedexID:   "15", // Pokédex Hoenn original
			Description: "Une région tropicale avec beaucoup d'eau et 135 nouveaux Pokémon.",
		},
		{
			ID:          "sinnoh",
			Name:        "sinnoh",
			DisplayName: "Sinnoh",
			PokedexID:   "6", // Pokédex Sinnoh original
			Description: "Une région montagneuse avec 107 nouveaux Pokémon.",
		},
		{
			ID:          "unova",
			Name:        "unova",
			DisplayName: "Unys (Unova)",
			PokedexID:   "8", // Pokédex Unova original
			Description: "Une région moderne inspirée de New York avec 156 nouveaux Pokémon.",
		},
		{
			ID:          "kalos",
			Name:        "kalos",
			DisplayName: "Kalos",
			PokedexID:   "12", // Pokédex Central Kalos
			Description: "Une région inspirée de la France avec 72 nouveaux Pokémon.",
		},
		{
			ID:          "alola",
			Name:        "alola",
			DisplayName: "Alola",
			PokedexID:   "16", // Pokédex Alola (Melemele)
			Description: "Un archipel tropical inspiré d'Hawaï avec 88 nouveaux Pokémon.",
		},
		{
			ID:          "galar",
			Name:        "galar",
			DisplayName: "Galar",
			PokedexID:   "27", // Pokédex Galar
			Description: "Une région inspirée du Royaume-Uni avec 89 nouveaux Pokémon.",
		},
	}
}

// GetRegionByID retourne une région spécifique par son ID
func GetRegionByID(regionID string) *Region {
	regions := GetAllRegions()
	for i := range regions {
		if regions[i].ID == regionID {
			return &regions[i]
		}
	}
	return nil
}
