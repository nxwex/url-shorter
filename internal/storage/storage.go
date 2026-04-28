package storage

import (
	"encoding/json"
	"fmt"
	"log"
	"os"
	"sync"
	"time"
)

type URLInfo struct {
	LongURL   string    `json:"long_url"`
	CreatedAt time.Time `json:"created_at"`
}

type URLStorage struct {
	mu       sync.RWMutex
	urls     map[string]URLInfo // [короткая] длинная
	filepath string
}

func NewURLStorage(path string) *URLStorage {
	s := &URLStorage{
		urls:     make(map[string]URLInfo),
		filepath: path,
	}

	s.Load()
	return s
}

func (s *URLStorage) Save(shortURL, longURL string) {
	s.mu.Lock()
	s.urls[shortURL] = URLInfo{
		LongURL:   longURL,
		CreatedAt: time.Now(),
	}
	s.mu.Unlock()

	if err := s.Keep(); err != nil {
		log.Printf("ошибка записи в файл: %v", err)
	}
}

func (s *URLStorage) Get(shortURL string) (string, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	info, exists := s.urls[shortURL]
	return info.LongURL, exists
}

func (s *URLStorage) GetAll() map[string]URLInfo {
	s.mu.Lock()
	defer s.mu.Unlock()
	res := make(map[string]URLInfo)
	for k, v := range s.urls {
		res[k] = v
	}
	return res
}

func (s *URLStorage) Keep() error {
	s.mu.Lock()
	defer s.mu.Unlock()

	file, err := os.OpenFile(s.filepath, os.O_WRONLY|os.O_CREATE|os.O_TRUNC, 0644)
	if err != nil {
		return fmt.Errorf("ошибка при открытии файла: %w", err)
	}
	defer file.Close()

	encoder := json.NewEncoder(file)
	encoder.SetIndent("", "  ")

	return encoder.Encode(s.urls)
}

func (s *URLStorage) Load() error {
	file, err := os.Open(s.filepath)
	if err != nil {
		if os.IsNotExist(err) {
			return nil
		}
		return fmt.Errorf("another error: %w", err)
	}
	defer file.Close()

	s.mu.Lock()
	defer s.mu.Unlock()

	return json.NewDecoder(file).Decode(&s.urls)
}
