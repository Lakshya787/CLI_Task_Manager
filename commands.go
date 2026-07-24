package main

import (
	"fmt"
)

func (t Task) Add() {
	Tasks = append(Tasks, t)
}

func Display() {
	fmt.Println(Tasks)
}

func (t Task)Delete() bool{
	h:=-1
	for i:=0;i<len(Tasks);i++{
		if (Tasks[i].id==t.id){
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

func (t Task) Completed() bool{
	h:=-1
	for i:=0;i<len(Tasks);i++{
		if (Tasks[i].id==t.id){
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