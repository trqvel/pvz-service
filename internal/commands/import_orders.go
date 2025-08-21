package commands

import (
	"context"
	"encoding/json"
	"fmt"
	"os"

	"github.com/spf13/cobra"
	"gitlab.ozon.dev/trqvel/homework/internal/domain/models"
	"gitlab.ozon.dev/trqvel/homework/internal/domain/services"
)

// ImportOrdersCommand - команда для импорта заказов из JSON-файла.
// Считывает массив заказов из указанного файла и добавляет их в систему.
func ImportOrdersCommand(root *cobra.Command, svc *services.Service) {
	imp := &cobra.Command{
		Use: "import-orders",
		RunE: func(cmd *cobra.Command, _ []string) error {
			file, _ := cmd.Flags().GetString("file")
			f, err := os.Open(file)
			if err != nil {
				PrintErr(err)
				return nil
			}
			var orders []models.Order
			if err := json.NewDecoder(f).Decode(&orders); err != nil {
				PrintErr(err)
				return nil
			}
			ctx := context.Background()
			n, err := svc.Import(ctx, orders)
			if err != nil {
				PrintErr(err)
				return nil
			}
			fmt.Printf("IMPORTED: %d\n", n)
			return nil
		},
		SilenceUsage: true,
	}
	imp.Flags().String("file", "", "Путь к JSON файлу с заказами")

	root.AddCommand(imp)
}
