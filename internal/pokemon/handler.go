package pokemon

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

func RegisterRoutes(r *gin.Engine, s *Service) {
	g := r.Group("/pokemon")
	g.GET("/:id", func(c *gin.Context) {
		id, _ := strconv.Atoi(c.Param("id"))
		p, err := s.GetByID(c, id)
		if err != nil {
			c.JSON(http.StatusNotFound, gin.H{"err": err.Error()})
		}
		c.JSON(http.StatusOK, p)
	})
	g.GET("/:id/evolution", func(c *gin.Context) {
		id, _ := strconv.Atoi(c.Param("id"))
		e, err := s.GetEvolution(c, id)
		if err != nil {
			c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
			return
		}
		c.JSON(http.StatusOK, e)
	})
}