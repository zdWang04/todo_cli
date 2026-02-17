package cmd

import (
	"fmt"

	"github.com/spf13/cobra"
	"github.com/zdWang04/todo_cli/internal/clierr"
	"github.com/zdWang04/todo_cli/internal/model"
)

var modifyCmd = &cobra.Command{
	Use:   "modify",
	Short: "change todo-item",
	Long:  ``,
	Run:   runModifyCommand,
}

func runModifyCommand(cmd *cobra.Command, args []string) {
	index, err := cmd.Flags().GetInt("index")
	if err != nil {
		err = clierr.New("modify", "index", "parse index error", err)
		fmt.Println(err)
		return
	}

	var tl model.ToDoList
	if tl, err = model.Load(tl); err != nil {
		err = clierr.New("modify", "", "load `db_file` error", err)
		fmt.Println(err)
		return
	}
	if index < 0 || index > len(tl) {
		err = clierr.New("modify", "index", "invalid index", err)
		fmt.Println(err)
		return
	}
	toModifyTodoItem := &tl[index-1]

	if cmd.Flags().Changed("done") {
		isDone, err := cmd.Flags().GetBool("done")
		if err != nil {
			err = clierr.New("modify", "done", "prase flag error", err)
			fmt.Println(err)
			return
		}
		toModifyTodoItem.WithDone(isDone)
	}

	if cmd.Flags().Changed("description") {
		desc, err := cmd.Flags().GetString("description")
		if err != nil {
			err = clierr.New("modify", "description", "prase flag error", err)
			fmt.Println(err)
			return
		}
		toModifyTodoItem.WithDesc(desc)
	}
	if cmd.Flags().Changed("title") {
		title, err := cmd.Flags().GetString("title")
		if err != nil {
			err = clierr.New("modify", "title", "prase flag error", err)
			fmt.Println(err)
			return
		}
		toModifyTodoItem.WithTitle(title)
	}

	if cmd.Flags().Changed("priority") {
		priority, err := cmd.Flags().GetInt("priority")
		if err != nil {
			err = clierr.New("modify", "priority", "prase flag error", err)
			fmt.Println(err)
			return
		}
		toModifyTodoItem.WithLevel(model.ItemLevel(priority))
	}

	if err = tl.Save(); err != nil {
		err = clierr.New("modify", "", "save `db_file` error", err)
		fmt.Println(err)
		return
	}
	fmt.Println("------------------Modify------------------")
	fmt.Println(toModifyTodoItem.RenderSingleItem(index))
	fmt.Println("------------------Modify------------------")
}

func init() {
	rootCmd.AddCommand(modifyCmd)

	modifyCmd.Flags().IntP("index", "i", 1, "the index of todo-item that to be modified")
	modifyCmd.Flags().BoolP("done", "d", false, "mark done todo-item")
	modifyCmd.Flags().StringP("description", "dd", "", "modify description")
	modifyCmd.Flags().StringP("title", "t", "", "modify title")
	modifyCmd.Flags().IntP("priority", "p", 0, "modify priority")

}
