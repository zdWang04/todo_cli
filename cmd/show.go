/*
Copyright © 2026 NAME HERE <EMAIL ADDRESS>
*/
package cmd

import (
	"fmt"
	"os"
	"text/tabwriter"

	"github.com/spf13/cobra"
	"github.com/zdWang04/todo_cli/internal/clierr"
	"github.com/zdWang04/todo_cli/internal/model"
)

// showCmd represents the show command
var showCmd = &cobra.Command{
	Use:   "show",
	Short: "show todo-item",
	Long:  `--all if true by default, and when specify --index, it will only display the index-th todo-item, please notice that index starts from 1`,
	Run:   runshowCommand,
}

func runshowCommand(cmd *cobra.Command, args []string) {
	// 读取 db_file
	var tl model.ToDoList
	tl, err := model.Load(tl)
	if len(tl) == 0 {
		fmt.Println("没有任何 todo 事项")
		return
	}

	if err != nil {
		err = clierr.New("show", " ", "db_file 读取错误", err)
		fmt.Println(err)
		return
	}

	if cmd.Flags().Changed("index") {
		// 如果用户修改了 index， 就不进行 --all 的逻辑
		// index flag 解析
		idx, err := cmd.Flags().GetInt("index")
		if err != nil {
			err = clierr.New("show", "--index / -i", "参数解析错误", err)
			fmt.Println(err)
			return
		}
		// 判断索引是否合法
		if idx <= 0 || idx > len(tl) {
			err = clierr.New("show", "--index / -i", fmt.Sprintf("index 不合法，输入：%v，期望范围在(1 ~ %v)", idx, len(tl)), err)
			fmt.Println(err)
			return
		}

		fmt.Println(tl[idx-1].RenderSingleItem(idx))
		return
	}

	// all flag 解析
	all, err := cmd.Flags().GetBool("all")
	if err != nil {
		err = clierr.New("show", "--all / -a", "参数解析错误", err)
		fmt.Println(err)
		return
	}
	// 多行输出的对齐用 tabwriter 实现
	w := tabwriter.NewWriter(os.Stdout, 0, 0, 3, ' ', 0)
	fmt.Fprintln(w, "ID\tSTATUS\tTITLE\tPRIORITY\tTIME")
	for i, item := range tl {
		if !all && item.Done { // 非 all 时，只展示未完成的； all 时，全部都展示
			continue
		}
		row := item.ToRow(i + 1)
		fmt.Fprintf(w, "%s\t%s\t%s\t%s\t%s\n", row[0], row[1], row[2], row[3], row[4])
	}
	w.Flush()
}

func init() {
	rootCmd.AddCommand(showCmd)
	showCmd.Flags().BoolP("all", "a", false, "show all todo")
	showCmd.Flags().IntP("index", "i", -1, "show the index-th todo-item, index starts from 1")

	// 指定这两个 flag 互斥
	showCmd.MarkFlagsMutuallyExclusive("all", "index")
}
