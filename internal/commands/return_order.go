package commands

import (
	"context"
	"fmt"

	"github.com/spf13/cobra"
	"gitlab.ozon.dev/trqvel/homework/internal/domain/services"
)

// ReturnOrderCommand - команда для возврата заказа курьеру.
// Возвращает заказ по его идентификатору.
func ReturnOrderCommand(root *cobra.Command, svc *services.Service) {
	retCourier := &cobra.Command{
		Use: "return-order",
		RunE: func(cmd *cobra.Command, _ []string) error {
			oid, _ := cmd.Flags().GetString("order-id")
			ctx := context.Background()
			if err := svc.ReturnCourier(ctx, oid); err != nil {
				PrintErr(err)
			} else {
				fmt.Printf("ORDER_RETURNED: %s\n", oid)
			}
			return nil
		},
		SilenceUsage: true,
	}
	retCourier.Flags().String("order-id", "", "ID заказа")

	root.AddCommand(retCourier)
}
