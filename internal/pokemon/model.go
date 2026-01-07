package pokemon

type PokemonAPI struct {
	ID     int    `json:"id"`
	Name   string `json:"name"`
	Height int    `json:"height"`
	Weight int    `json:"weight"`
	Types  []struct {
		Slot int `json:"slot"`
		Type struct {
			Name string `json:"name"`
		} `json:"type"`
	} `json:"types"`
}


type Pokemon struct {
	ID     int      `json:"id"`
	Name   string   `json:"name"`
	Height int      `json:"height"`
	Weight int      `json:"weight"`
	Types  []string `json:"types"`
}

type EvolutionChainAPI struct {
	Chain EvolutionNodeAPI `json:"chain"`
}

type EvolutionNodeAPI struct {
	Species struct {
		Name string `json:"name"`
	} `json:"species"`
	EvolvesTo []EvolutionNodeAPI `json:"evolves_to"`
}

type EvolutionNode struct {
	Name      string          `json:"name"`
	EvolvesTo []EvolutionNode `json:"evolves_to,omitempty"`
}
