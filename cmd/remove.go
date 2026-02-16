/*
Copyright © 2026 NAME HERE <EMAIL ADDRESS>
*/
package cmd

import (
	"fmt"
	"slices"

	"github.com/spf13/cobra"
	"github.com/zdWang04/todo_cli/internal/clierr"
	"github.com/zdWang04/todo_cli/internal/model"
)

// removeCmd represents the remove command
var removeCmd = &cobra.Command{
	Use:   "remove",
	Short: "remove todo-item",
	Long:  `\nspecify the index of todo-item and that will be removed`,
	Run:   runRemoveCmd,
}

func runRemoveCmd(cmd *cobra.Command, args []string) {
	var tl model.ToDoList
	tl, err := model.Load(tl)
	if err != nil {
		err = clierr.New("remove", "", "文件读取失败", err)
		fmt.Print(err)
		return
	}

	index, err := cmd.Flags().GetInt("index")
	if err != nil {
		err = clierr.New("remove", "index", "flag 解析错误", err)
		fmt.Print(err)
		return
	}
	if index < 1 || index > len(tl) {
		err = clierr.New("remove", "index", fmt.Sprintf("index 不合法，应该在 1 ~ %v", len(tl)), err)
		fmt.Print(err)
		return
	}

	toDeleteItem := tl[index-1]
	fmt.Println("------------------Delete------------------")
	fmt.Print(toDeleteItem.RenderSingleItem(index - 1))
	fmt.Println("------------------Delete------------------")
	tl = slices.Delete(tl, index-1, index)

	err = tl.Save()
	if err != nil {
		err = clierr.New("remove", "index", "db_file 读取错误", err)
		fmt.Print(err)
		return
	}
}

func init() {
	rootCmd.AddCommand(removeCmd)
	removeCmd.Flags().IntP("index", "i", 0, "specify the index of todo-item that will be removed")

}
