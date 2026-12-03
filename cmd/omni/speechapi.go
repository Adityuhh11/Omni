package main

import (
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"log"
	"sync"

	"omni/internal/config"
	"omni/internal/secrets"
	"omni/internal/speechapi"
)

// speechAPIKeyName is where the transcription endpoint's key is kept in the credential store.
const speechAPIKeyName = "speech-api-key"

// speechAPI switches the local transcription endpoint (internal/speechapi) on and off as [dictation] api says.
type speechAPI struct {
	srv *speechapi.Server

	mu      sync.Mutex
	problem string
}

// Apply starts or stops the endpoint for the settings.
func (a *speechAPI) Apply(c config.Dictation) {
	a.mu.Lock()
	defer a.mu.Unlock()
	a.problem = ""
	if !c.API {
		a.srv.Stop()
		return
	}
	key, err := a.key()
	if err == nil {
		err = a.srv.Start(c.APIPort, key)
	}
	if err != nil {
		a.problem = err.Error()
		log.Printf("speech api: %v", err)
	}
}

// Key is the endpoint's key, made the first time it is asked for.
func (a *speechAPI) Key() (string, error) {
	a.mu.Lock()
	defer a.mu.Unlock()
	return a.key()
}

func (a *speechAPI) key() (string, error) {
	key, err := secrets.Get(speechAPIKeyName)
	if err == nil && key != "" {
		return key, nil
	}
	if err != nil && !errors.Is(err, secrets.ErrNotFound) {
		return "", fmt.Errorf("read the transcription key from the credential store: %w", err)
	}
	return newSpeechAPIKey()
}

// NewKey replaces the key, so a program that had the old one is answered no more, and serves with the new one.
func (a *speechAPI) NewKey(c config.Dictation) (string, error) {
	a.mu.Lock()
	key, err := newSpeechAPIKey()
	a.mu.Unlock()
	if err != nil {
		return "", err
	}
	a.Apply(c)
	return key, nil
}

func newSpeechAPIKey() (string, error) {
	b := make([]byte, 24)
	if _, err := rand.Read(b); err != nil {
		return "", fmt.Errorf("make the transcription key: %w", err)
	}
	key := "omni-" + hex.EncodeToString(b)
	if err := secrets.Set(speechAPIKeyName, key); err != nil {
		return "", fmt.Errorf("keep the transcription key in the credential store: %w", err)
	}
	return key, nil
}

// Problem is why the endpoint is not serving although switched on, or "".
func (a *speechAPI) Problem() string {
	a.mu.Lock()
	defer a.mu.Unlock()
	return a.problem
}
