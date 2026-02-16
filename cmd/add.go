package cmd

import (
	"fmt"

	"github.com/spf13/cobra"
	"github.com/zdWang04/todo_cli/internal/clierr"
	"github.com/zdWang04/todo_cli/internal/model"
)

var addCmd = &cobra.Command{
	Use:   "add",
	Short: "\nadd a todo-item",
	Long: `
\neg:
    ./todo_cli -p 2 -t shopping -p buy shoes`,
	Run: runAddCommand,
}

func runAddCommand(cmd *cobra.Command, args []string) {
	// priority flag 解析
	priority, err := cmd.Flags().GetInt("priority")
	if err != nil {
		err = clierr.New("add", "--priority / -p", "flag parse error", err)
		fmt.Println(err)
		return
	}

	// 判断 priority 是否合法
	if priority < 0 || priority > 3 {
		err = clierr.New("add", "--priority / -p", "priority invalid，should be 0, 1, 2, 3", nil)
		fmt.Println(err)
		return
	}

	// description flag 解析
	description, err := cmd.Flags().GetString("description")
	if err != nil {
		err = clierr.New("add", "--description / -d", "flag parse error", err)
		fmt.Println(err)
		return
	}

	// title flag 解析
	title, err := cmd.Flags().GetString("title")
	if err != nil {
		err = clierr.New("add", "--title / -t", "flag parse error", err)
		fmt.Println(err)
		return
	}

	// 读取 db_file
	var tl model.ToDoList
	tl, err = model.Load(tl)
	if err != nil {
		err = clierr.New("add", " ", "reading `db_file` error", err)
		fmt.Println(err)
		return
	}

	// 创建并添加新的 todo item
	new_todo := model.NewToDoItem().WithLevel(model.ItemLevel(priority)).WithDesc(description).WithTitle(title)
	tl = append(tl, *new_todo)

	// 保存 db_file
	if err = tl.Save(); err != nil {
		err = clierr.New("add", " ", "save `db_file` error", err)
		fmt.Println(err)
		return
	}
}

func init() {
	rootCmd.AddCommand(addCmd)
	addCmd.Flags().IntP("priority", "p", 0, "set the priority of todo-item(0 Unknown, 1 Minor, 2 Major, 3 Critical)")
	addCmd.Flags().StringP("description", "d", "some desc", "add some description")
	addCmd.Flags().StringP("title", "t", "some title", "add some title")
}
