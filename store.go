package main

import (
	"encoding/json"
	"errors"
	"os"
	"sync"
)

var errDuplicate = errors.New("shipment already exists")

// Store keeps the chain in a JSON file, so it is still there after a restart.
type Store struct {
	mu    sync.Mutex
	path  string
	chain *Chain
}

func NewStore(path string) (*Store, error) {
	s := &Store{path: path}
	data, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			s.chain = NewChain()
			return s, s.saveLocked()
		}
		return nil, err
	}
	if len(data) == 0 {
		s.chain = NewChain()
		return s, s.saveLocked()
	}
	var c Chain
	if err := json.Unmarshal(data, &c); err != nil {
		return nil, err
	}
	if len(c.Blocks) == 0 {
		c = *NewChain()
	}
	s.chain = &c
	return s, nil
}

func (s *Store) saveLocked() error {
	data, err := json.MarshalIndent(s.chain, "", "  ")
	if err != nil {
		return err
	}
	tmp := s.path + ".tmp"
	if err := os.WriteFile(tmp, data, 0644); err != nil {
		return err
	}
	return os.Rename(tmp, s.path)
}

func (s *Store) Save() error {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.saveLocked()
}

func (s *Store) Chain() *Chain {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.chain
}

// AddShipment checks the shipment, then writes it as a new block.
func (s *Store) AddShipment(sh Shipment) (Block, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, exists := s.chain.Latest(sh.ID); exists {
		return Block{}, errDuplicate
	}
	b := s.chain.Add(sh)
	if err := s.saveLocked(); err != nil {
		return Block{}, err
	}
	return b, nil
}

// UpdateShipment writes a new block with the changed shipment.
// The old blocks stay on the chain, so the history is never lost.
func (s *Store) UpdateShipment(sh Shipment) (Block, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	b := s.chain.Add(sh)
	if err := s.saveLocked(); err != nil {
		return Block{}, err
	}
	return b, nil
}
