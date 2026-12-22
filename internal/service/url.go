package service

import (
	"crypto/rand"
	"fmt"
	"math/big"
	"net/url"
)

const (
	charset    = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789"
	maxRetries = 5
)

type Storage interface {
	Set(shortCode string, originalURL string)
	Get(shortCode string) (string, bool)
	Exists(shortCode string) bool
}

type URLService struct {
	storage      Storage
	generateCode func(int) (string, error)
}

func NewURLService(
	storage Storage,
	generateCode func(int) (string, error),
) *URLService {
	return &URLService{
		storage:      storage,
		generateCode: generateCode,
	}
}

func (s *URLService) ShortenURL(originalURL string) (string, error) {
	err := validateURL(originalURL)
	if err != nil {
		return "", err
	}
	for attempts := 0; attempts < maxRetries; attempts++ {

		shortCode, err := s.generateCode(6)
		if err != nil {
			return "", err
		}

		if !s.storage.Exists(shortCode) {
			s.storage.Set(shortCode, originalURL)
			return shortCode, nil
		}
	}

	return "", fmt.Errorf("unable to generate unique short code")
}
func (s *URLService) GetOriginalURL(shortCode string) (string, bool) {
	return s.storage.Get(shortCode)
}

func GenerateShortCode(length int) (string, error) {
	result := make([]byte, length)

	for i := range result {
		n, err := rand.Int(rand.Reader, big.NewInt(int64(len(charset))))
		if err != nil {
			return "", err
		}

		result[i] = charset[n.Int64()]
	}

	return string(result), nil
}

func validateURL(originalURL string) error {
	parsedURL, err := url.Parse(originalURL)

	if err != nil {
		return err
	}

	if parsedURL.Scheme != "http" && parsedURL.Scheme != "https" {
		return fmt.Errorf("invalid scheme: %s (only http and https are allowed)", parsedURL.Scheme)

	}

	if parsedURL.Host == "" {
		return fmt.Errorf("url host cannot be empty")
	}

	return nil
}
