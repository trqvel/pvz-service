package file_test

import (
	"context"
	"os"
	"testing"
	"time"

	"gitlab.ozon.dev/trqvel/homework/internal/domain/models"
	file "gitlab.ozon.dev/trqvel/homework/internal/storage/file"
)

func TestRepoIntegration(t *testing.T) {
	t.Parallel()

	tmp, err := os.CreateTemp(t.TempDir(), "orders-*.json")
	if err != nil {
		t.Fatalf("unable to create temp file: %v", err)
	}
	_ = tmp.Close()

	repo, err := file.New(tmp.Name())
	if err != nil {
		t.Fatalf("new repo: %v", err)
	}

	ctx := context.Background()
	order := models.Order{
		ID:        "order-1",
		UserID:    "user-1",
		Status:    models.StatusNew,
		ExpiresAt: time.Now().Add(time.Hour),
		CreatedAt: time.Now(),
		Price:     100,
	}

	if err := repo.Save(ctx, order); err != nil {
		t.Fatalf("save: %v", err)
	}

	got, err := repo.Find(ctx, "order-1")
	if err != nil {
		t.Fatalf("find: %v", err)
	}
	if got.ID != order.ID {
		t.Fatalf("expected id %s, got %s", order.ID, got.ID)
	}

	order.Status = models.StatusIssued
	if err := repo.Update(ctx, order); err != nil {
		t.Fatalf("update: %v", err)
	}

	got, _ = repo.Find(ctx, "order-1")
	if got.Status != models.StatusIssued {
		t.Fatalf("expected status ISSUED, got %v", got.Status)
	}

	list, err := repo.ListByUser(ctx, "user-1")
	if err != nil {
		t.Fatalf("list: %v", err)
	}
	if len(list) != 1 {
		t.Fatalf("expected 1 item, got %d", len(list))
	}

	rets, err := repo.ListReturns(ctx)
	if err != nil {
		t.Fatalf("list returns: %v", err)
	}
	if len(rets) != 0 {
		t.Fatalf("expected 0 returns, got %d", len(rets))
	}

	hist, err := repo.History(ctx)
	if err != nil {
		t.Fatalf("history: %v", err)
	}
	if len(hist) == 0 {
		t.Fatalf("expected non-empty history")
	}

	histBy, err := repo.HistoryByOrder(ctx, "order-1")
	if err != nil {
		t.Fatalf("history by order: %v", err)
	}
	if len(histBy) < 2 {
		t.Fatalf("expected at least 2 history items, got %d", len(histBy))
	}
}
