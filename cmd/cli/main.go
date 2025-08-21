package main

import (
	"bufio"
	"fmt"
	"log"
	"os"
	"strings"

	"github.com/spf13/cobra"
	"gitlab.ozon.dev/trqvel/homework/internal/commands"
	"gitlab.ozon.dev/trqvel/homework/internal/domain/services"
	file "gitlab.ozon.dev/trqvel/homework/internal/storage/file"
)

func main() {
	store, err := file.New("orders.json")
	if err != nil {
		log.Fatal(err)
	}
	svc := services.New(store)

	root := &cobra.Command{
		Use:          "pvz-cli",
		SilenceUsage: true,
	}

	// Инициализация всех команд
	commands.InitCommands(root, svc)

	sc := bufio.NewScanner(os.Stdin)
	fmt.Println("pvz-cli; type 'exit' to quit")
	for {
		fmt.Print("pvz> ")
		if !sc.Scan() {
			break
		}
		line := strings.TrimSpace(sc.Text())
		if line == "exit" {
			break
		}
		if line == "" {
			continue
		}
		root.SetArgs(strings.Fields(line))
		_ = root.Execute()
	}
}
