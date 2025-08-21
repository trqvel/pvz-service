package services_test

import (
	"context"
	"errors"
	"fmt"
	"testing"
	"time"

	minimock "github.com/gojuno/minimock/v3"

	"gitlab.ozon.dev/trqvel/homework/internal/domain/models"
	"gitlab.ozon.dev/trqvel/homework/internal/domain/repository"
	"gitlab.ozon.dev/trqvel/homework/internal/domain/services"
	errdefs "gitlab.ozon.dev/trqvel/homework/internal/errdefs"
)

func TestServiceAcceptSuccess(t *testing.T) {
	t.Parallel()

	mc := minimock.NewController(t)
	defer mc.Finish()

	repoMock := repository.NewOrderRepositoryMock(mc)

	called := false
	repoMock.SaveFunc = func(_ context.Context, o models.Order) error {
		called = true
		if o.Status != models.StatusNew {
			t.Fatalf("unexpected status: %v", o.Status)
		}
		if o.Price != 105.0 {
			t.Fatalf("unexpected calculated price: %.2f", o.Price)
		}
		return nil
	}

	s := services.New(repoMock)

	price, err := s.Accept(context.Background(), "123", "u-1", time.Now().Add(time.Hour), 5, 100, models.PackageBag)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if price != 105.0 {
		t.Fatalf("expected price 105.0, got %.2f", price)
	}
	if !called {
		t.Fatalf("expected Save to be called")
	}
}
func TestServiceAcceptValidationError(t *testing.T) {
	t.Parallel()

	mc := minimock.NewController(t)
	defer mc.Finish()

	repoMock := repository.NewOrderRepositoryMock(mc)

	s := services.New(repoMock)

	_, err := s.Accept(context.Background(), "", "u-1", time.Now().Add(time.Hour), 0, 100, models.PackageNone)
	if err == nil {
		t.Fatalf("expected validation error, got nil")
	}
	if !errors.Is(err, errdefs.ErrValidationFailed) {
		t.Fatalf("expected ErrValidationFailed, got %v", err)
	}
}

func TestServiceIssueSuccess(t *testing.T) {
	t.Parallel()

	mc := minimock.NewController(t)
	defer mc.Finish()

	repoMock := repository.NewOrderRepositoryMock(mc)

	order := models.Order{
		ID:        "o-1",
		UserID:    "user-1",
		Status:    models.StatusNew,
		ExpiresAt: time.Now().Add(time.Hour),
	}

	repoMock.FindFunc = func(_ context.Context, id string) (*models.Order, error) {
		if id != "o-1" {
			t.Fatalf("unexpected id: %s", id)
		}
		return &order, nil
	}
	repoMock.UpdateFunc = func(_ context.Context, o models.Order) error {
		if o.Status != models.StatusIssued {
			t.Fatalf("expected status ISSUED, got %v", o.Status)
		}
		return nil
	}

	s := services.New(repoMock)

	processed, errs := s.Issue(context.Background(), "user-1", []string{"o-1"})
	if len(errs) != 0 {
		t.Fatalf("unexpected errors: %v", errs)
	}
	if len(processed) != 1 || processed[0] != "o-1" {
		t.Fatalf("unexpected processed list: %v", processed)
	}
}

func TestServiceReturnCourier(t *testing.T) {
	t.Parallel()

	now := time.Now()

	cases := []struct {
		name         string
		order        models.Order
		wantErr      error
		updateCalled bool
	}{
		{
			name: "success",
			order: models.Order{
				ID:        "o-1",
				UserID:    "u-1",
				Status:    models.StatusNew,
				ExpiresAt: now.Add(-time.Hour),
				CreatedAt: now,
			},
			wantErr:      nil,
			updateCalled: true,
		},
		{
			name: "issued error",
			order: models.Order{
				ID:        "o-2",
				UserID:    "u-1",
				Status:    models.StatusIssued,
				ExpiresAt: now.Add(-time.Hour),
				CreatedAt: now,
			},
			wantErr:      errdefs.ErrOrderIssued,
			updateCalled: false,
		},
		{
			name: "storage not expired",
			order: models.Order{
				ID:        "o-3",
				UserID:    "u-1",
				Status:    models.StatusNew,
				ExpiresAt: now.Add(time.Hour),
				CreatedAt: now,
			},
			wantErr:      errdefs.ErrStorageExpired,
			updateCalled: false,
		},
	}

	for _, tc := range cases {
		tc := tc
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			mc := minimock.NewController(t)
			defer mc.Finish()

			repoMock := repository.NewOrderRepositoryMock(mc)
			repoMock.FindFunc = func(_ context.Context, id string) (*models.Order, error) {
				return &tc.order, nil
			}
			updated := false
			repoMock.UpdateFunc = func(_ context.Context, o models.Order) error {
				updated = true
				if o.Status != models.StatusCompleted {
					t.Fatalf("expected COMPLETED status, got %v", o.Status)
				}
				return nil
			}
			s := services.New(repoMock)
			err := s.ReturnCourier(context.Background(), tc.order.ID)
			if !errors.Is(err, tc.wantErr) {
				t.Fatalf("expected error %v, got %v", tc.wantErr, err)
			}
			if updated != tc.updateCalled {
				t.Fatalf("update called mismatch: expected %v, got %v", tc.updateCalled, updated)
			}
		})
	}
}

func TestServiceClientReturn(t *testing.T) {
	t.Parallel()
	now := time.Now()
	within := now.Add(-10 * time.Hour)
	late := now.Add(-72 * time.Hour)

	cases := []struct {
		name      string
		order     models.Order
		issueTime time.Time
		wantErr   error
		processed int
	}{
		{
			name: "success",
			order: models.Order{
				ID:        "o-1",
				UserID:    "u-1",
				Status:    models.StatusIssued,
				ExpiresAt: now.Add(time.Hour),
				CreatedAt: now,
			},
			issueTime: within,
			wantErr:   nil,
			processed: 1,
		},
		{
			name: "late return",
			order: models.Order{
				ID:        "o-2",
				UserID:    "u-1",
				Status:    models.StatusIssued,
				ExpiresAt: now.Add(time.Hour),
				CreatedAt: now,
			},
			issueTime: late,
			wantErr:   errdefs.ErrLateReturn,
			processed: 0,
		},
		{
			name: "wrong status",
			order: models.Order{
				ID:        "o-3",
				UserID:    "u-1",
				Status:    models.StatusNew,
				ExpiresAt: now.Add(time.Hour),
				CreatedAt: now,
			},
			issueTime: within,
			wantErr:   errdefs.ErrValidationFailed,
			processed: 0,
		},
	}

	for _, tc := range cases {
		tc := tc
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			mc := minimock.NewController(t)
			defer mc.Finish()
			repoMock := repository.NewOrderRepositoryMock(mc)

			repoMock.FindFunc = func(_ context.Context, id string) (*models.Order, error) {
				return &tc.order, nil
			}
			repoMock.HistoryFunc = func(_ context.Context) ([]models.OrderHistoryItem, error) {
				return []models.OrderHistoryItem{{OrderID: tc.order.ID, Status: models.StatusIssued, Timestamp: tc.issueTime}}, nil
			}
			updated := false
			repoMock.UpdateFunc = func(_ context.Context, o models.Order) error {
				updated = true
				if o.Status != models.StatusReturned {
					t.Fatalf("expected RETURNED status, got %v", o.Status)
				}
				if o.ReturnedAt == nil {
					t.Fatalf("expected ReturnedAt to be set")
				}
				return nil
			}
			s := services.New(repoMock)
			processed, errs := s.ClientReturn(context.Background(), tc.order.UserID, []string{tc.order.ID})
			if tc.wantErr == nil {
				if len(errs) != 0 {
					t.Fatalf("unexpected errors: %v", errs)
				}
			} else {
				if len(errs) != 1 || !errors.Is(errs[tc.order.ID], tc.wantErr) {
					t.Fatalf("expected error %v, got %v", tc.wantErr, errs)
				}
			}
			if len(processed) != tc.processed {
				t.Fatalf("expected processed %d, got %d", tc.processed, len(processed))
			}
			if (updated && tc.wantErr != nil) || (!updated && tc.wantErr == nil) {
				t.Fatalf("update called mismatch")
			}
		})
	}
}

func TestServiceScroll(t *testing.T) {
	t.Parallel()
	orders := []*models.Order{}
	for i := 1; i <= 5; i++ {
		orders = append(orders, &models.Order{ID: fmt.Sprintf("%d", i), UserID: "u-1"})
	}
	mc := minimock.NewController(t)
	defer mc.Finish()
	repoMock := repository.NewOrderRepositoryMock(mc)
	repoMock.ListByUserFunc = func(_ context.Context, userID string) ([]*models.Order, error) {
		return orders, nil
	}
	s := services.New(repoMock)
	first, next, err := s.Scroll(context.Background(), "u-1", "", 2)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(first) != 2 || first[0].ID != "1" || next != "2" {
		t.Fatalf("pagination mismatch on first page")
	}
	second, next2, err := s.Scroll(context.Background(), "u-1", next, 2)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(second) != 2 || second[0].ID != "3" || next2 != "4" {
		t.Fatalf("pagination mismatch on second page")
	}
}

func TestServiceImportAndHistory(t *testing.T) {
	t.Parallel()
	mc := minimock.NewController(t)
	defer mc.Finish()
	repoMock := repository.NewOrderRepositoryMock(mc)
	saveCount := 0
	repoMock.SaveFunc = func(_ context.Context, order models.Order) error {
		saveCount++
		return nil
	}
	repoMock.SaveBatchFunc = func(_ context.Context, batch []models.Order) error {
		saveCount += len(batch)
		return nil
	}
	items := []models.Order{{ID: "1"}, {ID: "2"}, {ID: "3"}}
	s := services.New(repoMock)
	n, err := s.Import(context.Background(), items)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if n != len(items) || saveCount != len(items) {
		t.Fatalf("import mismatch: %d %d", n, saveCount)
	}

	repoMock.HistoryByOrderFunc = func(_ context.Context, id string) ([]models.OrderHistoryItem, error) {
		return []models.OrderHistoryItem{{OrderID: id, Status: models.StatusNew, Timestamp: time.Now()}}, nil
	}
	hist, err := s.OrderHistory(context.Background(), "1")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(hist) != 1 || hist[0].OrderID != "1" {
		t.Fatalf("unexpected history result")
	}
}
