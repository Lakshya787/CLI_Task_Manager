package main

import (
	"fmt"
)

func  Add_Task(t Task) {
	Tasks = append(Tasks, t)
}

func Display_Tasks() {
	fmt.Println(Tasks)
}

func Delete_Task(TaskName string) bool{
	h:=-1
	for i:=0;i<len(Tasks);i++{
		if (Tasks[i].Name==TaskName){
			h=i
		}
	}
	if (h>-1){
		fmt.Println("Task deleted successfully")
		Tasks = append(Tasks[:h], Tasks[h+1:]...)
		return true
	}else{
		fmt.Println("Not found")
		return false
	}
}

func  Completed_Tasks(TaskName string) bool{
	h:=-1
	for i:=0;i<len(Tasks);i++{
		if (Tasks[i].Name==TaskName){
			h=i
		}
	}
	if (h>-1){
		Tasks[h].Finished=true
		fmt.Println("Task marked as finished")
		return true
	}else{
		fmt.Println("Task not found")
		return false
	}
}