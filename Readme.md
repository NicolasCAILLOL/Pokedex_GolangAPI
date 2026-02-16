# Pokémon Tracker

Projet d'exploration des Pokédex régionaux utilisant l'API PokéAPI.

## Installation

### Prérequis
- Go 1.21 ou plus récent

### Lancement
```bash
cd src
go run main.go
```

Ouvrir http://localhost:8080

## Fonctionnalités

- **Recherche** : Trouve un Pokémon par son nom
- **Filtres** : Par type (Feu, Eau...) et statistiques (HP, Attaque, Défense)
- **Pagination** : Navigation par pages de 20 Pokémon
- **Favoris** : Sauvegarde tes Pokémon préférés

## Structure du projet

```
pokemon-tracker/
├── src/
│   ├── main.go
│   ├── controllers/
│   ├── services/
│   ├── routes/
│   └── helper/
├── templates/
├── assets/css/
└── favorites.json
```

## API utilisée

**PokéAPI v2** : https://pokeapi.co/api/v2

Endpoints :
- `/pokedex/{id}` - Liste des Pokémon d'une région
- `/pokemon/{id}` - Détails d'un Pokémon
- `/pokemon-species/{id}` - Infos d'espèce (description, légendaire...)

## Routes de l'application

- `/` - Page d'accueil
- `/pokedex?region={id}` - Pokédex d'une région
- `/pokemon?id={id}` - Détails d'un Pokémon
- `/favorites` - Liste des favoris

