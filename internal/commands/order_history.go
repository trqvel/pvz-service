package commands

import (
	"context"
	"fmt"

	"github.com/spf13/cobra"
	"gitlab.ozon.dev/trqvel/homework/internal/domain/services"
)

// OrderHistoryCommand - команда для получения истории изменения статусов заказов.
// Выводит полный список изменений статусов всех заказов с указанием времени.
func OrderHistoryCommand(root *cobra.Command, svc *services.Service) {
	history := &cobra.Command{
		Use: "order-history",
		RunE: func(cmd *cobra.Command, _ []string) error {
			ctx := context.Background()
			hist, err := svc.History(ctx)
			if err != nil {
				PrintErr(err)
				return nil
			}
			for _, item := range hist {
				fmt.Printf("HISTORY: %s %s %s\n", item.OrderID, item.Status, item.Timestamp.Format("2006-01-02 15:04"))
			}
			return nil
		},
		SilenceUsage: true,
	}
	root.AddCommand(history)
}
