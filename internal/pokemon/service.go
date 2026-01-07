package pokemon

import (
	"context"
	"errors"
	"godex/pkg/pokeapi"
)


var ErrNotFound = errors.New("pokemon not found")

type Service struct {
	client *pokeapi.Client
	cache map[int]Pokemon
}

func NewService(c *pokeapi.Client) *Service {
	return &Service{
		client: c,
		cache: make(map[int]Pokemon),
	}
}

func (s *Service) GetByID (ctx context.Context, id int) (Pokemon, error) {
	if p, ok := s.cache[id]; ok {
		return p, nil
	}

	var api PokemonAPI
	if err := s.client.FetchPokemon(ctx, id, &api); err!=nil {
		return Pokemon{}, ErrNotFound
	}

	p := mapPokemon(api)
	s.cache[id] = p
	return p, nil
}

func (s *Service) GetEvolution(ctx context.Context, id int) (EvolutionNode, error) {
	var species struct {
		EvolutionChain struct {
			URL string `json:"url"`
		} `json:"evolution_chain"`
	}

	if err := s.client.FetchSpecies(ctx, id, &species); err != nil {
		return EvolutionNode{}, ErrNotFound
	}

	var chain EvolutionChainAPI
	if err := s.client.FetchEvolution(ctx, species.EvolutionChain.URL, &chain); err != nil {
		return EvolutionNode{}, ErrNotFound
	}

	return parseEvolution(chain.Chain), nil
}


func mapPokemon(api PokemonAPI) Pokemon {
	types := []string{}
	for _, t := range api.Types {
		types = append(types, t.Type.Name)
	}

	return Pokemon{
		ID:     api.ID,
		Name:   api.Name,
		Height: api.Height,
		Weight: api.Weight,
		Types:  types,
	}
}



func parseEvolution(n EvolutionNodeAPI) EvolutionNode {
	node := EvolutionNode{Name: n.Species.Name}
	for _, e := range n.EvolvesTo {
		node.EvolvesTo = append(node.EvolvesTo, parseEvolution(e))
	}
	return node
}