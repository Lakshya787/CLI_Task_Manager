package main

import "fmt"

func Add_Task(t Task) bool {
	Tasks = append(Tasks, t)

	if err := SaveTasks(); err != nil {
		fmt.Println("Error saving tasks:", err)
		return false
	}

	fmt.Println("Task added successfully")
	return true
}

func Display_Tasks() {
	fmt.Println(Tasks)
}

func Delete_Task(TaskName string) bool {
	h := -1

	for i := 0; i < len(Tasks); i++ {
		if Tasks[i].Name == TaskName {
			h = i
			break
		}
	}

	if h == -1 {
		fmt.Println("Task not found")
		return false
	}

	Tasks = append(Tasks[:h], Tasks[h+1:]...)

	if err := SaveTasks(); err != nil {
		fmt.Println("Error saving tasks:", err)
		return false
	}

	fmt.Println("Task deleted successfully")
	return true
}

func Completed_Tasks(TaskName string) bool {
	h := -1

	for i := 0; i < len(Tasks); i++ {
		if Tasks[i].Name == TaskName {
			h = i
			break
		}
	}

	if h == -1 {
		fmt.Println("Task not found")
		return false
	}

	Tasks[h].Finished = true

	if err := SaveTasks(); err != nil {
		fmt.Println("Error saving tasks:", err)
		return false
	}

	fmt.Println("Task marked as finished")
	return true
}