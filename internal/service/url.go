package service

import (
	"context"
	"crypto/rand"
	"errors"
	"fmt"
	"math/big"
	"net/url"
	"strconv"
	"strings"

	"github.com/Anku55/url-shortener/internal/domain"
)

const (
	charset    = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789"
	maxRetries = 5
)

type Storage interface {
	Set(ctx context.Context, shortCode string, originalURL string) error
	Get(ctx context.Context, shortCode string) (string, error)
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

func (s *URLService) ShortenURL(ctx context.Context, originalURL string) (string, error) {
	err := validateURL(originalURL)
	if err != nil {
		return "", err
	}

	for attempts := 0; attempts < maxRetries; attempts++ {
		shortCode, err := s.generateCode(6)
		if err != nil {
			return "", err
		}

		err = s.storage.Set(ctx, shortCode, originalURL)
		if err == nil {
			return shortCode, nil
		}

		if errors.Is(err, domain.ErrCodeAlreadyExists) {
			continue
		}

		return "", err
	}

	return "", fmt.Errorf("unable to generate unique short code after %d attempts", maxRetries)
}

func (s *URLService) GetOriginalURL(ctx context.Context, shortCode string) (string, error) {
	return s.storage.Get(ctx, shortCode)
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
		return fmt.Errorf(
			"%w: malformed URL: %v",
			domain.ErrInvalidURL,
			err,
		)
	}

	if parsedURL.Scheme != "http" && parsedURL.Scheme != "https" {
		return fmt.Errorf(
			"%w: invalid scheme %q (only http and https are allowed)",
			domain.ErrInvalidURL,
			parsedURL.Scheme,
		)
	}

	if parsedURL.Hostname() == "" {
		return fmt.Errorf(
			"%w: URL hostname cannot be empty",
			domain.ErrInvalidURL,
		)
	}
	if strings.HasSuffix(parsedURL.Host, ":") {
		return fmt.Errorf(
			"%w: port cannot be empty",
			domain.ErrInvalidURL,
		)
	}
	port := parsedURL.Port()

	if port != "" {
		portNumber, err := strconv.Atoi(port)

		if err != nil || portNumber > 65535 {
			return fmt.Errorf(
				"%w: invalid port %q",
				domain.ErrInvalidURL,
				port,
			)
		}
	}

	return nil
}
