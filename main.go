package main

import (
	"crypto/sha256"
	"encoding/binary"
	"example/hello/internal/base62"
	"net/url"
	"time"
)

func main() {
	// initiate config
	// initiate storage
	storage := InitiateStorage(&StorageConfig{})
	// initiate logging
	// initiate http server
	// DI
	handleUrlShortener()
}

func handleUrlShortener(request ShortenUrlRequest, storage Storage) {
	userID := ""

	if request.Alias != nil && *request.Alias != "" {
	}

	newUrl := CreateShortenedUrl(request)

	newUrl.UserID = userID

	storage.Save()
}

func CreateShortenedUrl(request ShortenUrlRequest) Url {
	// validate if the originalUrl is a valid URL
	if !IsUrl(request.OriginalUrl) {
		panic("Invalid URL")
	}

	// generate a short URL
	hashInBytes := sha256.Sum256([]byte(request.OriginalUrl))
	hashUint64 := binary.BigEndian.Uint64(hashInBytes[:32])
	shortResult := base62.Encode(hashUint64)
	// store the mapping of originalUrl to short URL along with userID

	newUrl := Url{
		Original: request.OriginalUrl,
		Short:    shortResult,
	}

	if request.Expiry != nil && request.Expiry.After(time.Now()) {
		newUrl.ExpiresAt = request.Expiry
	}

	return newUrl
}

func IsUrl(str string) bool {
	u, err := url.Parse(str)
	return err == nil && u.Scheme != "" && u.Host != ""
}

type Url struct {
	Original  string
	Short     string
	UserID    string
	ExpiresAt *time.Time
}

type User struct {
	ID    string
	Email string
}

type ShortenUrlRequest struct {
	OriginalUrl string     `json:"original_url"`
	Alias       *string    `json:"alias,omitempty"`
	Expiry      *time.Time `json:"expiry,omitempty"`
}
