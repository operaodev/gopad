// Package storage keeps domain records in NSGo's local key-value storage.
package storage

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"sync"

	"github.com/operaodev/gopad/internal/application/ports"
	"github.com/operaodev/gopad/internal/domain"
)

const gamepadKeyPrefix = "gamepad:"

var _ ports.GamepadRepository = (*GamepadRepository)(nil)

// Storage is the part of core.Storage the repositories use.
type Storage interface {
	GetItem(key string) (string, bool)
	SetItem(key, value string) error
	RemoveItem(key string)
}

// GamepadRepository stores Gamepad records as JSON under the address.
type GamepadRepository struct {
	mu      sync.Mutex
	storage Storage
}

// NewGamepadRepository wraps the app's local storage.
func NewGamepadRepository(storage Storage) *GamepadRepository {
	return &GamepadRepository{storage: storage}
}

// Create stores a new Gamepad. It fails with domain.ErrGamepadExists when the
// address already has information.
func (r *GamepadRepository) Create(ctx context.Context, gamepad domain.Gamepad) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	gamepad.Address = domain.NormalizeAddress(gamepad.Address)
	if gamepad.Address == "" {
		return domain.ErrGamepadAddressRequired
	}

	r.mu.Lock()
	defer r.mu.Unlock()

	key := gamepadKey(gamepad.Address)
	if _, ok := r.storage.GetItem(key); ok {
		return domain.ErrGamepadExists
	}
	return r.save(key, gamepad)
}

// Update replaces the information saved for the gamepad's address. It fails
// with domain.ErrGamepadNotFound when nothing is saved yet.
func (r *GamepadRepository) Update(ctx context.Context, gamepad domain.Gamepad) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	gamepad.Address = domain.NormalizeAddress(gamepad.Address)
	if gamepad.Address == "" {
		return domain.ErrGamepadAddressRequired
	}

	r.mu.Lock()
	defer r.mu.Unlock()

	key := gamepadKey(gamepad.Address)
	if _, ok := r.storage.GetItem(key); !ok {
		return domain.ErrGamepadNotFound
	}
	return r.save(key, gamepad)
}

// Get returns the information saved for address.
func (r *GamepadRepository) Get(ctx context.Context, address string) (domain.Gamepad, error) {
	if err := ctx.Err(); err != nil {
		return domain.Gamepad{}, err
	}
	address = domain.NormalizeAddress(address)
	if address == "" {
		return domain.Gamepad{}, domain.ErrGamepadAddressRequired
	}

	r.mu.Lock()
	defer r.mu.Unlock()

	value, ok := r.storage.GetItem(gamepadKey(address))
	if !ok {
		return domain.Gamepad{}, domain.ErrGamepadNotFound
	}
	var gamepad domain.Gamepad
	if err := json.Unmarshal([]byte(value), &gamepad); err != nil {
		return domain.Gamepad{}, fmt.Errorf("decode gamepad %s: %w", address, err)
	}
	gamepad.Address = address
	gamepad.Brand = strings.TrimSpace(gamepad.Brand)
	gamepad.Model = strings.TrimSpace(gamepad.Model)
	return gamepad, nil
}

func (r *GamepadRepository) save(key string, gamepad domain.Gamepad) error {
	gamepad.Brand = strings.TrimSpace(gamepad.Brand)
	gamepad.Model = strings.TrimSpace(gamepad.Model)
	value, err := json.Marshal(gamepad)
	if err != nil {
		return fmt.Errorf("encode gamepad %s: %w", gamepad.Address, err)
	}
	if err := r.storage.SetItem(key, string(value)); err != nil {
		return fmt.Errorf("store gamepad %s: %w", gamepad.Address, err)
	}
	return nil
}

func gamepadKey(address string) string {
	return gamepadKeyPrefix + address
}
