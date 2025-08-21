package commands

import (
	"context"
	"fmt"
	"time"

	"github.com/spf13/cobra"
	"gitlab.ozon.dev/trqvel/homework/internal/domain/models"
	"gitlab.ozon.dev/trqvel/homework/internal/domain/services"
)

// AcceptOrderCommand - команда для принятия заказа от курьера.
// Принимает заказ с указанными параметрами и рассчитывает итоговую стоимость.
func AcceptOrderCommand(root *cobra.Command, svc *services.Service) {
	accept := &cobra.Command{
		Use: "accept-order",
		RunE: func(cmd *cobra.Command, _ []string) error {
			oid, _ := cmd.Flags().GetString("order-id")
			uid, _ := cmd.Flags().GetString("user-id")
			expStr, _ := cmd.Flags().GetString("expires")
			weight, _ := cmd.Flags().GetFloat64("weight")
			price, _ := cmd.Flags().GetFloat64("price")
			packageStr, _ := cmd.Flags().GetString("package")

			exp, _ := time.Parse("2006-01-02", expStr)
			packageType := models.PackageType(packageStr)

			ctx := context.Background()
			totalPrice, err := svc.Accept(ctx, oid, uid, exp, weight, price, packageType)
			if err != nil {
				PrintErr(err)
			} else {
				fmt.Printf("ORDER_ACCEPTED: %s\n", oid)
				fmt.Printf("PACKAGE: %s\n", packageType)
				fmt.Printf("TOTAL_PRICE: %.2f\n", totalPrice)
			}
			return nil
		},
		SilenceUsage: true,
	}
	accept.Flags().String("order-id", "", "ID заказа")
	accept.Flags().String("user-id", "", "ID пользователя")
	accept.Flags().String("expires", "", "Срок хранения в формате YYYY-MM-DD")
	accept.Flags().Float64("weight", 0, "Вес заказа в кг")
	accept.Flags().Float64("price", 0, "Цена заказа")
	accept.Flags().String("package", "", "Тип упаковки: bag, box, envelope, bag+envelope, box+envelope")

	root.AddCommand(accept)
}
