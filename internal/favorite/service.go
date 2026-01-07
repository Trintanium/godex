package favorite

import (
	"errors"
	"time"
)

var ErrExists = errors.New("already favorited")

type Service struct {
	data map[int]Favorite
}

func NewService() *Service {
	return &Service{data: make(map[int]Favorite)}
}

func (s *Service) Add(id int, note string) error {
	if _, ok := s.data[id]; ok {
		return ErrExists
	}
	s.data[id] = Favorite{
		PokemonID: id,
		Note:      note,
		CreatedAt: time.Now(),
	}
	return nil
}

func (s *Service) All() []Favorite {
	var out []Favorite
	for _, v := range s.data {
		out = append(out, v)
	}
	return out
}

func (s *Service) Delete(id int) {
	delete(s.data, id)
}
