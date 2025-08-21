package commands

import (
	"context"
	"fmt"

	"github.com/spf13/cobra"
	"gitlab.ozon.dev/trqvel/homework/internal/domain/models"
	"gitlab.ozon.dev/trqvel/homework/internal/domain/services"
)

// ListOrdersCommand - команда для получения списка заказов.
// Поддерживает фильтрацию по пользователю, наличию в ПВЗ и количеству последних заказов.
func ListOrdersCommand(root *cobra.Command, svc *services.Service) {
	list := &cobra.Command{
		Use: "list-orders",
		RunE: func(cmd *cobra.Command, _ []string) error {
			uid, _ := cmd.Flags().GetString("user-id")
			inPvz, _ := cmd.Flags().GetBool("in-pvz")
			last, _ := cmd.Flags().GetInt("last")

			ctx := context.Background()
			orders, err := svc.List(ctx, uid)
			if err != nil {
				PrintErr(err)
				return nil
			}

			filteredOrders := orders
			if inPvz {
				inPvzOrders := make([]*models.Order, 0)
				for _, o := range orders {
					if o.Status == models.StatusNew {
						inPvzOrders = append(inPvzOrders, o)
					}
				}
				filteredOrders = inPvzOrders
			}

			if last > 0 && last < len(filteredOrders) {
				start := len(filteredOrders) - last
				filteredOrders = filteredOrders[start:]
			}

			for _, o := range filteredOrders {
				packageType := o.Package
				if packageType == "" {
					packageType = "none"
				}

				weight := o.Weight
				price := o.Price

				fmt.Printf("ORDER: %s %s %s %s %s %.2f %.2f\n",
					o.ID, o.UserID, o.Status, o.ExpiresAt.Format("2006-01-02"),
					packageType, weight, price)
			}
			fmt.Printf("TOTAL: %d\n", len(filteredOrders))
			return nil
		},
		SilenceUsage: true,
	}
	list.Flags().String("user-id", "", "ID пользователя")
	list.Flags().Bool("in-pvz", false, "Показать только заказы в ПВЗ")
	list.Flags().Int("last", 0, "Показать только последние N заказов")

	root.AddCommand(list)
}
