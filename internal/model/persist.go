package model

import (
	"encoding/json"
	"os"
)

const db_file = "todo.json"

func Load(ToDoList) (ToDoList, error) {
	// 从本地读取已有的 todo 条目
	//  默认读取 db_file
	data, err := os.ReadFile(db_file)
	if err != nil {
		if os.IsNotExist(err) {
			return ToDoList{}, nil
		}
		return nil, err
	}

	var todo_list ToDoList
	err = json.Unmarshal(data, &todo_list)
	return todo_list, err
}

func (tl *(ToDoList)) Save() error {
	data, err := json.MarshalIndent(tl, "", "  ")
	if err != nil {
		return err
	}

	return os.WriteFile(db_file, data, 0644)

}
