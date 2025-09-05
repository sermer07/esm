package cmd

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"
)

func main() {
	rootCmd := &cobra.Command{
		Use:   "app",
		Short: "Пример CLI-приложения",
		Run: func(cmd *cobra.Command, args []string) {
			fmt.Println("Привет, мир!")
		},
	}

	cmdGreet := &cobra.Command{
		Use:   "greet",
		Short: "Выводит приветственное сообщение",
		Run: func(cmd *cobra.Command, args []string) {
			fmt.Println("Привет, пользователь!")
		},
	}

	rootCmd.AddCommand(cmdGreet)

	if err := rootCmd.Execute(); err != nil {
		fmt.Println(err)
		os.Exit(1)
	}
}
