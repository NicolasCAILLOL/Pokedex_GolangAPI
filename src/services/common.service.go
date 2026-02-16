package services

import (
	"encoding/json"
	"fmt"
	"io/ioutil"
	"net/http"
	"os"
	"time"
)

// ==================== STRUCTURES API POKEAPI ====================

// PokemonListResponse représente la réponse de l'API pour une liste de Pokémons
type PokemonListResponse struct {
	Count    int            `json:"count"`
	Next     string         `json:"next"`
	Previous string         `json:"previous"`
	Results  []NamedAPIItem `json:"results"`
}

// NamedAPIItem représente un élément basique avec nom et URL
type NamedAPIItem struct {
	Name string `json:"name"`
	URL  string `json:"url"`
}

// PokedexEntry représente une entrée dans un Pokédex régional
type PokedexEntry struct {
	EntryNumber    int          `json:"entry_number"`
	PokemonSpecies NamedAPIItem `json:"pokemon_species"`
}

// PokedexResponse représente la réponse complète d'un Pokédex
type PokedexResponse struct {
	ID              int            `json:"id"`
	Name            string         `json:"name"`
	IsMainSeries    bool           `json:"is_main_series"`
	Descriptions    []Description  `json:"descriptions"`
	Names           []Name         `json:"names"`
	PokemonEntries  []PokedexEntry `json:"pokemon_entries"`
	Region          NamedAPIItem   `json:"region"`
	VersionGroups   []NamedAPIItem `json:"version_groups"`
}

// Description représente une description dans une langue
type Description struct {
	Description string       `json:"description"`
	Language    NamedAPIItem `json:"language"`
}

// Name représente un nom dans une langue
type Name struct {
	Name     string       `json:"name"`
	Language NamedAPIItem `json:"language"`
}

// PokemonDetail représente les détails complets d'un Pokémon
type PokemonDetail struct {
	ID             int            `json:"id"`
	Name           string         `json:"name"`
	Height         int            `json:"height"`
	Weight         int            `json:"weight"`
	BaseExperience int            `json:"base_experience"`
	Sprites        Sprites        `json:"sprites"`
	Stats          []StatDetail   `json:"stats"`
	Types          []TypeSlot     `json:"types"`
	Abilities      []AbilitySlot  `json:"abilities"`
	Species        NamedAPIItem   `json:"species"`
}

// Sprites contient les images du Pokémon
type Sprites struct {
	FrontDefault string      `json:"front_default"`
	FrontShiny   string      `json:"front_shiny"`
	Other        OtherSprites `json:"other"`
}

// OtherSprites contient les sprites alternatifs
type OtherSprites struct {
	OfficialArtwork OfficialArtwork `json:"official-artwork"`
}

// OfficialArtwork contient l'artwork officiel
type OfficialArtwork struct {
	FrontDefault string `json:"front_default"`
}

// StatDetail représente une statistique d'un Pokémon
type StatDetail struct {
	BaseStat int          `json:"base_stat"`
	Effort   int          `json:"effort"`
	Stat     NamedAPIItem `json:"stat"`
}

// TypeSlot représente un type de Pokémon
type TypeSlot struct {
	Slot int          `json:"slot"`
	Type NamedAPIItem `json:"type"`
}

// AbilitySlot représente une capacité de Pokémon
type AbilitySlot struct {
	IsHidden bool         `json:"is_hidden"`
	Slot     int          `json:"slot"`
	Ability  NamedAPIItem `json:"ability"`
}

// PokemonSpecies représente les informations d'espèce d'un Pokémon
type PokemonSpecies struct {
	ID              int                 `json:"id"`
	Name            string              `json:"name"`
	Order           int                 `json:"order"`
	GenderRate      int                 `json:"gender_rate"`
	CaptureRate     int                 `json:"capture_rate"`
	BaseHappiness   int                 `json:"base_happiness"`
	IsBaby          bool                `json:"is_baby"`
	IsLegendary     bool                `json:"is_legendary"`
	IsMythical      bool                `json:"is_mythical"`
	HatchCounter    int                 `json:"hatch_counter"`
	HasGenderDiff   bool                `json:"has_gender_differences"`
	FormsSwitchable bool                `json:"forms_switchable"`
	GrowthRate      NamedAPIItem        `json:"growth_rate"`
	Generation      NamedAPIItem        `json:"generation"`
	Names           []Name              `json:"names"`
	FlavorTextEntries []FlavorTextEntry `json:"flavor_text_entries"`
	EvolutionChain  EvolutionChainRef   `json:"evolution_chain"`
}

// FlavorTextEntry représente une description dans un jeu
type FlavorTextEntry struct {
	FlavorText string       `json:"flavor_text"`
	Language   NamedAPIItem `json:"language"`
	Version    NamedAPIItem `json:"version"`
}

// EvolutionChainRef représente une référence à une chaîne d'évolution
type EvolutionChainRef struct {
	URL string `json:"url"`
}

// TypeDetail représente les détails complets d'un type
type TypeDetail struct {
	ID             int            `json:"id"`
	Name           string         `json:"name"`
	DamageRelations DamageRelations `json:"damage_relations"`
	Pokemon        []TypePokemon  `json:"pokemon"`
	Names          []Name         `json:"names"`
}

// DamageRelations représente les relations de dégâts d'un type
type DamageRelations struct {
	NoDamageTo       []NamedAPIItem `json:"no_damage_to"`
	HalfDamageTo     []NamedAPIItem `json:"half_damage_to"`
	DoubleDamageTo   []NamedAPIItem `json:"double_damage_to"`
	NoDamageFrom     []NamedAPIItem `json:"no_damage_from"`
	HalfDamageFrom   []NamedAPIItem `json:"half_damage_from"`
	DoubleDamageFrom []NamedAPIItem `json:"double_damage_from"`
}

// TypePokemon représente un Pokémon ayant un certain type
type TypePokemon struct {
	Slot    int          `json:"slot"`
	Pokemon NamedAPIItem `json:"pokemon"`
}

// ==================== STRUCTURES PERSONNALISÉES ====================

// Region représente une région Pokémon pour l'affichage
type Region struct {
	ID          string
	Name        string
	DisplayName string
	PokedexID   string
	Description string
}

// PokemonCard représente un Pokémon simplifié pour l'affichage en carte
type PokemonCard struct {
	ID          int
	Name        string
	DisplayName string
	Image       string
	Types       []string
	TypeColors  []string
}

// PokemonFull représente toutes les données d'un Pokémon pour la page détails
type PokemonFull struct {
	ID              int
	Name            string
	DisplayName     string
	Image           string
	Height          int
	Weight          int
	Types           []string
	TypeColors      []string
	HP              int
	Attack          int
	Defense         int
	SpecialAttack   int
	SpecialDefense  int
	Speed           int
	Abilities       []string
	Description     string
	IsLegendary     bool
	IsMythical      bool
	Generation      string
}

// ==================== FONCTIONS UTILITAIRES ====================

// GetTypeColor retourne la couleur associée à un type Pokémon
func GetTypeColor(typeName string) string {
	colors := map[string]string{
		"normal":   "#A8A878",
		"fire":     "#F08030",
		"water":    "#6890F0",
		"electric": "#F8D030",
		"grass":    "#78C850",
		"ice":      "#98D8D8",
		"fighting": "#C03028",
		"poison":   "#A040A0",
		"ground":   "#E0C068",
		"flying":   "#A890F0",
		"psychic":  "#F85888",
		"bug":      "#A8B820",
		"rock":     "#B8A038",
		"ghost":    "#705898",
		"dragon":   "#7038F8",
		"dark":     "#705848",
		"steel":    "#B8B8D0",
		"fairy":    "#EE99AC",
	}
	
	if color, exists := colors[typeName]; exists {
		return color
	}
	return "#777777" // Couleur par défaut
}

// GetFrenchTypeName retourne le nom français d'un type
func GetFrenchTypeName(englishName string) string {
	translations := map[string]string{
		"normal":   "Normal",
		"fire":     "Feu",
		"water":    "Eau",
		"electric": "Électrik",
		"grass":    "Plante",
		"ice":      "Glace",
		"fighting": "Combat",
		"poison":   "Poison",
		"ground":   "Sol",
		"flying":   "Vol",
		"psychic":  "Psy",
		"bug":      "Insecte",
		"rock":     "Roche",
		"ghost":    "Spectre",
		"dragon":   "Dragon",
		"dark":     "Ténèbres",
		"steel":    "Acier",
		"fairy":    "Fée",
	}
	
	if french, exists := translations[englishName]; exists {
		return french
	}
	return englishName
}

// CapitalizeFirst met en majuscule la première lettre
func CapitalizeFirst(s string) string {
	if len(s) == 0 {
		return s
	}
	return string(s[0]-32) + s[1:]
}

// ==================== CLIENT HTTP ====================

var client = &http.Client{
	Timeout: 10 * time.Second,
}

// MakeAPIRequest effectue une requête HTTP GET vers l'API et décode le JSON
func MakeAPIRequest(url string, target interface{}) (int, error) {
	request, requestErr := http.NewRequest(http.MethodGet, url, nil)
	if requestErr != nil {
		return http.StatusInternalServerError, fmt.Errorf("erreur création requête - %s", requestErr.Error())
	}

	response, responseErr := client.Do(request)
	if responseErr != nil {
		return http.StatusInternalServerError, fmt.Errorf("erreur envoi requête - %s", responseErr.Error())
	}
	defer response.Body.Close()

	if response.StatusCode != http.StatusOK {
		return response.StatusCode, fmt.Errorf("erreur API - statut %d", response.StatusCode)
	}

	decodeErr := json.NewDecoder(response.Body).Decode(target)
	if decodeErr != nil {
		return http.StatusInternalServerError, fmt.Errorf("erreur décodage JSON - %s", decodeErr.Error())
	}

	return http.StatusOK, nil
}


const favoritesFile = "../favorites.json"

type Favorite struct {
	ID   int    `json:"id"`
	Name string `json:"name"`
}

func LoadFavorites() ([]Favorite, error) {
	// Si le fichier n'existe pas, retourner une liste vide
	if _, err := os.Stat(favoritesFile); os.IsNotExist(err) {
		return []Favorite{}, nil
	}

	data, err := ioutil.ReadFile(favoritesFile)
	if err != nil {
		return nil, fmt.Errorf("erreur lecture fichier favoris - %s", err.Error())
	}

	var favorites []Favorite
	if err := json.Unmarshal(data, &favorites); err != nil {
		return nil, fmt.Errorf("erreur décodage favoris - %s", err.Error())
	}

	return favorites, nil
}

func SaveFavorites(favorites []Favorite) error {
	data, err := json.MarshalIndent(favorites, "", "  ")
	if err != nil {
		return fmt.Errorf("erreur encodage favoris - %s", err.Error())
	}

	if err := ioutil.WriteFile(favoritesFile, data, 0644); err != nil {
		return fmt.Errorf("erreur écriture fichier favoris - %s", err.Error())
	}

	return nil
}

// IsFavorite vérifie si un Pokémon est dans les favoris
func IsFavorite(pokemonID int) bool {
	favorites, err := LoadFavorites()
	if err != nil {
		return false
	}

	for _, fav := range favorites {
		if fav.ID == pokemonID {
			return true
		}
	}
	return false
}

func AddFavorite(pokemonID int, pokemonName string) error {
	favorites, err := LoadFavorites()
	if err != nil {
		return err
	}

	// Vérifier si déjà présent
	for _, fav := range favorites {
		if fav.ID == pokemonID {
			return nil // Déjà dans les favoris
		}
	}

	favorites = append(favorites, Favorite{ID: pokemonID, Name: pokemonName})
	return SaveFavorites(favorites)
}

func RemoveFavorite(pokemonID int) error {
	favorites, err := LoadFavorites()
	if err != nil {
		return err
	}

	newFavorites := []Favorite{}
	for _, fav := range favorites {
		if fav.ID != pokemonID {
			newFavorites = append(newFavorites, fav)
		}
	}

	return SaveFavorites(newFavorites)
}
