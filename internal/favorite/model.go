
package favorite

import "time"

type Favorite struct {
	PokemonID int       `json:"pokemon_id"`
	Note      string    `json:"note"`
	CreatedAt time.Time `json:"created_at"`
}
