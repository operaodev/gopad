package storage

import (
	"context"
	"errors"
	"testing"

	"github.com/operaodev/gopad/internal/domain"
)

type fakeStorage map[string]string

func (s fakeStorage) GetItem(key string) (string, bool) {
	value, ok := s[key]
	return value, ok
}

func (s fakeStorage) SetItem(key, value string) error {
	s[key] = value
	return nil
}

func (s fakeStorage) RemoveItem(key string) {
	delete(s, key)
}

func TestGamepadRepositoryCreateGetUpdate(t *testing.T) {
	repo := NewGamepadRepository(fakeStorage{})
	ctx := context.Background()
	gamepad := domain.Gamepad{
		Address: "  98:b6:ed:58:29:b5 ",
		Brand:   " Machenike ",
		Model:   " G6 ",
	}

	if err := repo.Create(ctx, gamepad); err != nil {
		t.Fatalf("Create: %v", err)
	}

	got, err := repo.Get(ctx, "98:B6:ED:58:29:B5")
	if err != nil {
		t.Fatalf("Get: %v", err)
	}
	want := domain.Gamepad{Address: "98:B6:ED:58:29:B5", Brand: "Machenike", Model: "G6"}
	if got != want {
		t.Fatalf("Get = %+v, want %+v", got, want)
	}

	if err := repo.Update(ctx, domain.Gamepad{
		Address: "98:B6:ED:58:29:B5",
		Brand:   "Machenike",
		Model:   "G6 Pro",
	}); err != nil {
		t.Fatalf("Update: %v", err)
	}
	got, err = repo.Get(ctx, "98:B6:ED:58:29:B5")
	if err != nil {
		t.Fatalf("Get after update: %v", err)
	}
	if got.Model != "G6 Pro" {
		t.Fatalf("model = %q, want G6 Pro", got.Model)
	}
}

func TestGamepadRepositoryErrors(t *testing.T) {
	repo := NewGamepadRepository(fakeStorage{})
	ctx := context.Background()
	gamepad := domain.Gamepad{Address: "AA:BB:CC:DD:EE:FF", Brand: "Brand", Model: "Model"}

	if err := repo.Create(ctx, gamepad); err != nil {
		t.Fatalf("Create: %v", err)
	}
	if err := repo.Create(ctx, gamepad); !errors.Is(err, domain.ErrGamepadExists) {
		t.Fatalf("duplicate Create = %v, want ErrGamepadExists", err)
	}
	if err := repo.Update(ctx, domain.Gamepad{Address: "11:22:33:44:55:66"}); !errors.Is(err, domain.ErrGamepadNotFound) {
		t.Fatalf("Update missing = %v, want ErrGamepadNotFound", err)
	}
	if _, err := repo.Get(ctx, "11:22:33:44:55:66"); !errors.Is(err, domain.ErrGamepadNotFound) {
		t.Fatalf("Get missing = %v, want ErrGamepadNotFound", err)
	}
	if _, err := repo.Get(ctx, "  "); !errors.Is(err, domain.ErrGamepadAddressRequired) {
		t.Fatalf("Get blank = %v, want ErrGamepadAddressRequired", err)
	}
}
