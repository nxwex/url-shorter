package storage

import (
	"sync"
)

type URLStorage struct {
	mu   sync.RWMutex
	urls map[string]string // [короткая] длинная
}

func NewURLStorage() *URLStorage {
	return &URLStorage{
		urls: make(map[string]string),
	}
}

func (s *URLStorage) Save(shortURL, longURL string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.urls[shortURL] = longURL
}

func (s *URLStorage) Get(shortURL string) (string, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	longURL, exists := s.urls[shortURL]
	return longURL, exists
}
