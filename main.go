package main

import (
	"godex/internal/favorite"
	"godex/internal/health"
	"godex/internal/pokemon"
	"godex/pkg/pokeapi"

	"github.com/gin-gonic/gin"
)

func main() {
	r := gin.Default()

	pokeClient := pokeapi.NewClient()
	pokemonService := pokemon.NewService(pokeClient)
	favoriteService := favorite.NewService()

	pokemon.RegisterRoutes(r, pokemonService)
	favorite.RegisterRoutes(r, favoriteService, pokemonService)
	health.RegisterRoutes(r)

	r.Run(":8080")
}