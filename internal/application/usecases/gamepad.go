// Package usecases holds the application operations the UI invokes.
package usecases

import (
	"context"

	"github.com/operaodev/gopad/internal/application/ports"
	"github.com/operaodev/gopad/internal/domain"
)

// GamepadUseCases reads and writes the information remembered per controller.
type GamepadUseCases struct {
	gamepads ports.GamepadRepository
}

// NewGamepadUseCases builds the gamepad use cases over a repository.
func NewGamepadUseCases(gamepads ports.GamepadRepository) *GamepadUseCases {
	return &GamepadUseCases{gamepads: gamepads}
}

// Get returns the information saved for an address.
func (uc *GamepadUseCases) Get(ctx context.Context, address string) (domain.Gamepad, error) {
	return uc.gamepads.Get(ctx, address)
}

// Create saves information for an address for the first time.
func (uc *GamepadUseCases) Create(ctx context.Context, gamepad domain.Gamepad) error {
	return uc.gamepads.Create(ctx, gamepad)
}

// Update replaces the information saved for an address.
func (uc *GamepadUseCases) Update(ctx context.Context, gamepad domain.Gamepad) error {
	return uc.gamepads.Update(ctx, gamepad)
}
