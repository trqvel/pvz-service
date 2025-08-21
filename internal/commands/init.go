package commands

import (
	"github.com/spf13/cobra"
	"gitlab.ozon.dev/trqvel/homework/internal/domain/services"
	workerpool "gitlab.ozon.dev/trqvel/homework/internal/workerpool"
)

// InitCommands - инициализация всех команд CLI приложения.
// Регистрирует все доступные команды в корневой команде.
func InitCommands(root *cobra.Command, svc *services.Service) {
	AcceptOrderCommand(root, svc)
	ReturnOrderCommand(root, svc)
	ProcessOrdersCommand(root, svc)
	ListOrdersCommand(root, svc)
	ListReturnsCommand(root, svc)
	OrderHistoryCommand(root, svc)
	ImportOrdersCommand(root, svc)
	ScrollOrdersCommand(root, svc)
	workerpool.ResizePoolCommand(root)
}
