package usecases

import (
	"context"
	"errors"
	"testing"

	"github.com/operaodev/gopad/internal/domain"
)

type fakeGamepadRepository map[string]domain.Gamepad

func (r fakeGamepadRepository) Create(_ context.Context, gamepad domain.Gamepad) error {
	if _, ok := r[gamepad.Address]; ok {
		return domain.ErrGamepadExists
	}
	r[gamepad.Address] = gamepad
	return nil
}

func (r fakeGamepadRepository) Update(_ context.Context, gamepad domain.Gamepad) error {
	if _, ok := r[gamepad.Address]; !ok {
		return domain.ErrGamepadNotFound
	}
	r[gamepad.Address] = gamepad
	return nil
}

func (r fakeGamepadRepository) Get(_ context.Context, address string) (domain.Gamepad, error) {
	gamepad, ok := r[address]
	if !ok {
		return domain.Gamepad{}, domain.ErrGamepadNotFound
	}
	return gamepad, nil
}

func TestGamepadUseCasesCreateUpdateGet(t *testing.T) {
	useCases := NewGamepadUseCases(fakeGamepadRepository{})
	ctx := context.Background()
	gamepad := domain.Gamepad{Address: "AA:BB:CC:DD:EE:FF", Brand: "Machenike", Model: "G6"}

	if err := useCases.Create(ctx, gamepad); err != nil {
		t.Fatalf("Create: %v", err)
	}
	if err := useCases.Create(ctx, gamepad); !errors.Is(err, domain.ErrGamepadExists) {
		t.Fatalf("duplicate Create = %v, want ErrGamepadExists", err)
	}

	got, err := useCases.Get(ctx, gamepad.Address)
	if err != nil {
		t.Fatalf("Get: %v", err)
	}
	if got != gamepad {
		t.Fatalf("Get = %+v, want %+v", got, gamepad)
	}

	gamepad.Model = "G6 Pro"
	if err := useCases.Update(ctx, gamepad); err != nil {
		t.Fatalf("Update: %v", err)
	}
	got, err = useCases.Get(ctx, gamepad.Address)
	if err != nil {
		t.Fatalf("Get after update: %v", err)
	}
	if got.Model != "G6 Pro" {
		t.Fatalf("model = %q, want G6 Pro", got.Model)
	}
}
