# Documentation du projet - Pokémon Tracker

## Description du projet

Ce projet consiste à créer un site web qui exploite l'API PokéAPI pour afficher les Pokédex des différentes régions Pokémon. 


## Fonctionnalités implémentées

### FT1 - Recherche
Barre de recherche pour trouver un Pokémon par son nom dans une région.

### FT2 - Filtres
Filtrage par type (Feu, Eau, etc.) et par statistiques (HP, Attaque, Défense). Les filtres sont cumulables.

### FT3 - Pagination
Système de pagination avec offset/limit (20 Pokémon par page) conforme à l'API PokéAPI.

### FT4 - Favoris
Système d'ajout/suppression de favoris avec sauvegarde persistante dans le fichier `favorites.json`.

## API utilisée

**PokéAPI v2** - https://pokeapi.co/api/v2

### Endpoints exploités

- `GET /pokedex/{id}` - Récupère la liste des Pokémon d'une région
- `GET /pokemon/{id}` - Récupère les détails d'un Pokémon
- `GET /pokemon-species/{id}` - Récupère les infos d'espèce (description, génération...)

## Routes de l'application

- `GET /` - Page d'accueil avec les régions
- `GET /pokedex?region={id}` - Pokédex d'une région avec recherche, filtres et pagination
- `GET /pokemon?id={id}` - Détails complets d'un Pokémon
- `GET /favorites` - Liste des Pokémon favoris
- `POST /favorite/toggle` - Ajouter ou retirer un Pokémon des favoris
- `GET /about` - Page à propos du projet

## Technologies utilisées

- **Backend** : Go (librairies standard uniquement)
- **Frontend** : HTML5 + CSS3
- **API** : PokéAPI v2
- **Stockage** : Fichier JSON pour les favoris

# FAQ - Gestion de projet

## Comment avez-vous décomposé le projet ? Quelles ont été les phases clés ?

J'ai décomposé le projet en plusieurs grandes étapes :

### 1. Choix de l'API et tests
J'ai d'abord cherché une API qui m'intéressait, mais je n'est rien trouvé. J'ai finalement choisi PokéAPI car la documentation est clair. J'ai ensuite testé les endpoints avec Postman pour voir comment les données étaient structurées et quels endpoints utiliser.

### 2. Structure du code
J'ai mis en place l'architecture du projet en créant les dossiers (controllers, services, routes, templates). J'ais tout de même limité la quantité de fichié pour ne pas me retrouvé avec des millié de variable et des fonction non utilisé.
### 3. Développement des fonctionnalités
J'ai développé les 4 fonctionnalités obligatoires une par une : d'abord la recherche, puis les filtres, la pagination, et enfin les favoris. Chaque fonctionnalité a été testée avant de passer à la suivante.

### 4. Interface HTML/CSS
Une fois le backend fonctionnel, j'ai créé les templates HTML et le CSS en m'inspirant du design du site de Pokémon.

### 5. Débogage et corrections
J'ai passé du temps à corriger les bugs, notamment les problèmes de templates et les erreurs de types.

### Ce que j'ai bien fait :
- J'ai priorisé les fonctionnalités obligatoires (FT1 à FT4) avant tout le reste
- J'ai testé régulièrement pour éviter d'accumuler trop de bugs

### Ce qui a pris plus de temps que prévu :
- La compréhension de l'API et de sa structure (surtout les Pokédex régionaux)
- Le débogage des templates Go (les erreurs n'étaient pas toujours claires)

### Tests avec Postman
- Avant de coder, j'ai testé tous les endpoints dans Postman pour voir la structure des données JSON
- Ça m'a permis de créer les bonnes structures en Go

## Installation et lancement

### Prérequis
- Go 1.21 ou plus récent

### Lancement
```bash
cd src
go run main.go
```

Ouvrir http://localhost:8080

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
├── favorites.json
└── README.md
```