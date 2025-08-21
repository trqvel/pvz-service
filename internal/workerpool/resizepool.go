package workerpool

import (
	"fmt"
	"runtime"
	"sync/atomic"

	"github.com/spf13/cobra"
)

var defaultSize int32 = int32(runtime.NumCPU())

// DefaultSize возвращает текущий размер пула по умолчанию.
func DefaultSize() int { return int(atomic.LoadInt32(&defaultSize)) }

// SetDefaultSize задаёт новый размер пула по умолчанию, не менее 1.
func SetDefaultSize(n int) {
	if n <= 0 {
		n = 1
	}
	atomic.StoreInt32(&defaultSize, int32(n))
}

// ResizePoolCommand добавляет CLI-команду `resize-pool --size N`,
// которая изменяет defaultSize для всех последующих операций.
func ResizePoolCommand(root *cobra.Command) {
	cmd := &cobra.Command{
		Use:   "resize-pool",
		Short: "Change worker pool size for subsequent operations",
		RunE: func(cmd *cobra.Command, _ []string) error {
			n, _ := cmd.Flags().GetInt("size")
			if n <= 0 {
				return fmt.Errorf("size must be positive")
			}
			SetDefaultSize(n)
			fmt.Printf("Worker pool size set to %d\n", n)
			return nil
		},
		SilenceUsage: true,
	}
	cmd.Flags().Int("size", 0, "new worker pool size (required)")
	_ = cmd.MarkFlagRequired("size")
	root.AddCommand(cmd)
}
