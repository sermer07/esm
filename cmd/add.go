package cmd

import (
	"fmt"

	"github.com/spf13/cobra"
)

// cleaner команда запуска демона очистки буферной таблицы от старых записей.
var add = &cobra.Command{
	Use:     "add [name] [snippet]",
	Short:   "Команда для добавления сниппета",
	Args:    cobra.ExactArgs(2),
	Example: "esm add my-snip \"echo my-snip\"",
	Run: func(cmd *cobra.Command, args []string) {
		name := args[0]
		snippet := args[1]
		fmt.Printf("Название сниппета: %s\n", name)
		fmt.Printf("Сниппета: %s\n", snippet)
	},
}
