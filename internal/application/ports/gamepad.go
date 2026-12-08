// Package ports declares the driven interfaces the application use cases use.
package ports

import (
	"context"

	"github.com/operaodev/gopad/internal/domain"
)

// GamepadRepository stores the information remembered per controller.
type GamepadRepository interface {
	Create(ctx context.Context, gamepad domain.Gamepad) error
	Update(ctx context.Context, gamepad domain.Gamepad) error
	Get(ctx context.Context, address string) (domain.Gamepad, error)
}
