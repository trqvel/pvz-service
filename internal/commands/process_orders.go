package commands

import (
	"context"
	"fmt"
	"strings"

	"github.com/spf13/cobra"
	"gitlab.ozon.dev/trqvel/homework/internal/domain/services"
)

// ProcessOrdersCommand - команда для выдачи заказов и приема возвратов от клиентов.
// Поддерживает два действия: issue (выдача) и return (возврат).
func ProcessOrdersCommand(root *cobra.Command, svc *services.Service) {
	process := &cobra.Command{
		Use: "process-orders",
		RunE: func(cmd *cobra.Command, _ []string) error {
			uid, _ := cmd.Flags().GetString("user-id")
			act, _ := cmd.Flags().GetString("action")
			raw, _ := cmd.Flags().GetString("order-ids")
			parts := strings.Split(raw, ",")
			ids := make([]string, 0, len(parts))
			for _, p := range parts {
				if p = strings.TrimSpace(p); p != "" {
					ids = append(ids, p)
				}
			}

			ctx := context.Background()
			var ok []string
			var errs map[string]error
			if act == "issue" {
				ok, errs = svc.Issue(ctx, uid, ids)
			} else {
				ok, errs = svc.ClientReturn(ctx, uid, ids)
			}
			for _, id := range ok {
				fmt.Printf("PROCESSED: %s\n", id)
			}
			for id, e := range errs {
				fmt.Printf("ERROR %s: %v\n", id, e)
			}
			return nil
		},
		SilenceUsage: true,
	}
	process.Flags().String("user-id", "", "ID пользователя")
	process.Flags().String("action", "", "Действие (issue или return)")
	process.Flags().String("order-ids", "", "Список ID заказов через запятую")

	root.AddCommand(process)
}
