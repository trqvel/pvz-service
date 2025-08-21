package file_test

import (
	"context"
	"errors"
	"os"
	"testing"
	"time"

	"gitlab.ozon.dev/trqvel/homework/internal/domain/models"
	errdefs "gitlab.ozon.dev/trqvel/homework/internal/errdefs"
	file "gitlab.ozon.dev/trqvel/homework/internal/storage/file"
)

func TestRepoSaveDuplicate(t *testing.T) {
	t.Parallel()
	tmp, _ := os.CreateTemp(t.TempDir(), "orders-*.json")
	_ = tmp.Close()
	repo, err := file.New(tmp.Name())
	if err != nil {
		t.Fatalf("new repo: %v", err)
	}
	order := models.Order{ID: "1", UserID: "u", Status: models.StatusNew, CreatedAt: time.Now()}
	if err := repo.Save(context.Background(), order); err != nil {
		t.Fatalf("first save: %v", err)
	}
	if err := repo.Save(context.Background(), order); !errors.Is(err, errdefs.ErrOrderAlreadyExists) {
		t.Fatalf("expected duplicate error, got %v", err)
	}
}

func TestRepoUpdateNotFound(t *testing.T) {
	t.Parallel()
	tmp, _ := os.CreateTemp(t.TempDir(), "orders-*.json")
	_ = tmp.Close()
	repo, _ := file.New(tmp.Name())
	err := repo.Update(context.Background(), models.Order{ID: "unknown"})
	if !errors.Is(err, errdefs.ErrOrderNotFound) {
		t.Fatalf("expected not found, got %v", err)
	}
}

func TestRepoHistoryByOrderNotFound(t *testing.T) {
	t.Parallel()
	tmp, _ := os.CreateTemp(t.TempDir(), "orders-*.json")
	_ = tmp.Close()
	repo, _ := file.New(tmp.Name())
	_, err := repo.HistoryByOrder(context.Background(), "no")
	if !errors.Is(err, errdefs.ErrOrderNotFound) {
		t.Fatalf("expected not found, got %v", err)
	}
}

func TestRepoListReturns(t *testing.T) {
	t.Parallel()
	tmp, _ := os.CreateTemp(t.TempDir(), "orders-*.json")
	_ = tmp.Close()
	repo, _ := file.New(tmp.Name())
	retOrder := models.Order{ID: "r1", UserID: "u", Status: models.StatusReturned, CreatedAt: time.Now()}
	newOrder := models.Order{ID: "n1", UserID: "u", Status: models.StatusNew, CreatedAt: time.Now()}
	_ = repo.Save(context.Background(), retOrder)
	_ = repo.Save(context.Background(), newOrder)
	list, err := repo.ListReturns(context.Background())
	if err != nil {
		t.Fatalf("list returns: %v", err)
	}
	if len(list) != 1 || list[0].ID != retOrder.ID {
		t.Fatalf("unexpected returns list: %v", list)
	}
}
