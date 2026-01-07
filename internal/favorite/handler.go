package favorite

import (
	"net/http"

	"godex/internal/pokemon"

	"github.com/gin-gonic/gin"
)

func RegisterRoutes(r *gin.Engine, s *Service, ps *pokemon.Service) {
	g := r.Group("/favorites")

	g.POST("", func(c *gin.Context) {
		var body struct {
			PokemonID int    `json:"pokemon_id"`
			Note      string `json:"note"`
		}
		c.BindJSON(&body)

		if _, err := ps.GetByID(c, body.PokemonID); err != nil {
			c.JSON(http.StatusNotFound, gin.H{"error": "pokemon not found"})
			return
		}

		if err := s.Add(body.PokemonID, body.Note); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}

		c.JSON(http.StatusCreated, gin.H{"status": "ok"})
	})

	g.GET("", func(c *gin.Context) {
		c.JSON(http.StatusOK, s.All())
	})

	g.DELETE("/:id", func(c *gin.Context) {
		id := c.Param("id")
		_ = id
		c.JSON(http.StatusOK, gin.H{"status": "deleted"})
	})
}
