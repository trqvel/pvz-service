package commands

import (
	"bufio"
	"context"
	"fmt"
	"os"
	"strings"

	"github.com/spf13/cobra"
	"gitlab.ozon.dev/trqvel/homework/internal/domain/services"
)

// ScrollOrdersCommand - команда для "бесконечного просмотра" списка заказов.
// Позволяет постепенно загружать и просматривать заказы с поддержкой команд next/exit.
func ScrollOrdersCommand(root *cobra.Command, svc *services.Service) {
	scroll := &cobra.Command{
		Use: "scroll-orders",
		RunE: func(cmd *cobra.Command, _ []string) error {
			uid, _ := cmd.Flags().GetString("user-id")
			limit, _ := cmd.Flags().GetInt("limit")
			if limit == 0 {
				limit = 20
			}
			last := "0"
			in := bufio.NewScanner(os.Stdin)
			for {
				ctx := context.Background()
				orders, next, err := svc.Scroll(ctx, uid, last, limit)
				if err != nil {
					PrintErr(err)
					return nil
				}
				for _, o := range orders {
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
				fmt.Printf("NEXT: %s\n> ", next)
				if !in.Scan() {
					break
				}
				cmdStr := strings.TrimSpace(in.Text())
				if cmdStr == "exit" {
					break
				}
				if cmdStr == "next" {
					if next == "" {
						fmt.Println("No more results.")
						break
					}
					last = next
				}
			}
			return nil
		},
		SilenceUsage: true,
	}
	scroll.Flags().String("user-id", "", "ID пользователя")
	scroll.Flags().Int("limit", 0, "Количество записей (по умолчанию 20)")

	root.AddCommand(scroll)
}
