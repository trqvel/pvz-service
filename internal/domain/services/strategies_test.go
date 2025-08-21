package services_test

import (
	"errors"
	"testing"

	"gitlab.ozon.dev/trqvel/homework/internal/domain/models"
	"gitlab.ozon.dev/trqvel/homework/internal/domain/services"
	errdefs "gitlab.ozon.dev/trqvel/homework/internal/errdefs"
)

func TestFactory(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		pkgType models.PackageType
		wantErr bool
	}{
		{"none", models.PackageNone, false},
		{"bag", models.PackageBag, false},
		{"box", models.PackageBox, false},
		{"film", models.PackageFilm, false},
		{"bag+film", models.PackageBagFilm, false},
		{"box+film", models.PackageBoxFilm, false},
		{"invalid", "unknown", true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			s, err := services.Factory(tt.pkgType)
			if tt.wantErr {
				if err == nil {
					t.Fatalf("expected error for %s, got nil", tt.name)
				}
				if !errors.Is(err, errdefs.ErrInvalidPackage) {
					t.Fatalf("unexpected error: %v", err)
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			switch tt.pkgType {
			case models.PackageNone:
				if _, ok := s.(*services.NoPackageStrategy); !ok {
					t.Fatalf("expected NoPackageStrategy, got %T", s)
				}
			case models.PackageBag:
				if _, ok := s.(*services.BagStrategy); !ok {
					t.Fatalf("expected BagStrategy, got %T", s)
				}
			case models.PackageBox:
				if _, ok := s.(*services.BoxStrategy); !ok {
					t.Fatalf("expected BoxStrategy, got %T", s)
				}
			case models.PackageFilm:
				if _, ok := s.(*services.EnvelopeStrategy); !ok {
					t.Fatalf("expected EnvelopeStrategy, got %T", s)
				}
			case models.PackageBagFilm, models.PackageBoxFilm:
				if _, ok := s.(*services.CompositeStrategy); !ok {
					t.Fatalf("expected CompositeStrategy, got %T", s)
				}
			}
		})
	}
}

func TestStrategiesApply(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		s       services.PackageStrategy
		weight  float64
		price   float64
		want    float64
		wantErr error
	}{
		{"no package", &services.NoPackageStrategy{}, 1, 100, 100, nil},
		{"bag ok", &services.BagStrategy{}, 5, 100, 105, nil},
		{"bag too heavy", &services.BagStrategy{}, 15, 100, 100, errdefs.ErrWeightTooHeavy},
		{"box ok", &services.BoxStrategy{}, 20, 100, 120, nil},
		{"box too heavy", &services.BoxStrategy{}, 40, 100, 100, errdefs.ErrWeightTooHeavy},
		{"film", &services.EnvelopeStrategy{}, 100, 100, 101, nil},
		{"composite ok", &services.CompositeStrategy{Strategies: []services.PackageStrategy{&services.BagStrategy{}, &services.EnvelopeStrategy{}}}, 5, 100, 106, nil},
		{"composite weight error", &services.CompositeStrategy{Strategies: []services.PackageStrategy{&services.BoxStrategy{}, &services.EnvelopeStrategy{}}}, 40, 100, 100, errdefs.ErrWeightTooHeavy},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			got, err := tt.s.Apply(tt.weight, tt.price)
			if tt.wantErr != nil {
				if err == nil {
					t.Fatalf("expected error %v, got nil", tt.wantErr)
				}
				if !errors.Is(err, tt.wantErr) {
					t.Fatalf("expected error %v, got %v", tt.wantErr, err)
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if got != tt.want {
				t.Fatalf("expected price %.2f, got %.2f", tt.want, got)
			}
		})
	}
}
