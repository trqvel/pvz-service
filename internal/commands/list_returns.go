package commands

import (
	"context"
	"fmt"

	"github.com/spf13/cobra"
	"gitlab.ozon.dev/trqvel/homework/internal/domain/services"
)

// ListReturnsCommand - команда для получения списка возвращенных заказов.
// Поддерживает пагинацию через параметры page и limit.
func ListReturnsCommand(root *cobra.Command, svc *services.Service) {
	listRet := &cobra.Command{
		Use: "list-returns",
		RunE: func(cmd *cobra.Command, _ []string) error {
			page, _ := cmd.Flags().GetInt("page")
			limit, _ := cmd.Flags().GetInt("limit")
			if page <= 0 {
				page = 1
			}
			if limit <= 0 {
				limit = 10
			}

			ctx := context.Background()
			ret, err := svc.Returns(ctx)
			if err != nil {
				PrintErr(err)
				return nil
			}

			start := (page - 1) * limit
			end := start + limit
			if start >= len(ret) {
				start = 0
				end = 0
			}
			if end > len(ret) {
				end = len(ret)
			}

			for _, o := range ret[start:end] {
				returnedAt := ""
				if o.ReturnedAt != nil {
					returnedAt = o.ReturnedAt.Format("2006-01-02")
				}
				fmt.Printf("RETURN: %s %s %s\n", o.ID, o.UserID, returnedAt)
			}
			fmt.Printf("PAGE: %d LIMIT: %d\n", page, limit)
			return nil
		},
		SilenceUsage: true,
	}
	listRet.Flags().Int("page", 1, "Номер страницы")
	listRet.Flags().Int("limit", 10, "Количество записей на странице")

	root.AddCommand(listRet)
}
