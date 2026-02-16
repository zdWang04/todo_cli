package model

import (
	"fmt"
	"strconv"
	"time"
)

func (l ItemLevel) String() string {
	// ItemLevel 字符串化
	switch l {
	case 1:
		return "Minor"
	case 2:
		return "Major"
	case 3:
		return "Critical"
	default:
		return "Unknown"
	}
}

func NewToDoItem() *ToDoItem {
	// 新建 ToDoItem， 返回 ToDoItem 指针
	return &ToDoItem{
		Level:       Unknown,
		Title:       "",
		Desc:        "",
		CreatedTime: time.Now(),
		Done:        false,
	}
}

func (ti *ToDoItem) WithLevel(level ItemLevel) *ToDoItem {
	// 原地修改已创建好的 ToDoItem 的事件等级
	ti.Level = level
	return ti
}

func (ti *ToDoItem) WithTitle(title string) *ToDoItem {
	// 原地修改已创建好的 ToDoItem 的标题
	ti.Title = title
	return ti
}

func (ti *ToDoItem) WithDesc(desc string) *ToDoItem {
	// 原地修改已创建好的 ToDoItem 的描述
	ti.Desc = desc
	return ti
}

func (ti *ToDoItem) WithDone(done bool) *ToDoItem {
	// 原地修改已创建好的 ToDoItem 的完成状态
	ti.Done = done
	return ti
}

func (ti ToDoItem) ToRow(index int) []string {
	// 为多个 ToDoItem 渲染准备，不展示 Desc
	status := "⏳"
	if ti.Done {
		status = "✅"
	}
	return []string{
		strconv.Itoa(index),
		status,
		ti.Title,
		ti.Level.String(),
		ti.CreatedTime.Format("2006-01-02 15:04"),
	}
}

func (ti ToDoItem) RenderSingleItem(index int) string {
	// 用来渲染单个 ToDoItem
	// 单个 ToDoItem 可以完全展示
	status := "⏳"
	if ti.Done {
		status = "✅"
	}
	return fmt.Sprintf(
		"------------------------------------------\n"+
			"编号: %d\n"+
			"标题: %s\n"+
			"状态: %s\n"+
			"优先级: %s\n"+
			"描述: %s\n"+
			"创建时间: %s\n"+
			"------------------------------------------\n",
		index,
		ti.Title,
		status,
		ti.Level.String(),
		ti.Desc,
		ti.CreatedTime.Format("2006-01-02 15:04:05"),
	)
}
