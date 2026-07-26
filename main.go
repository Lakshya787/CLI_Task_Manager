package main

import (
	"bufio"
	"fmt"
	"os"
	"time"
)

func main() {
	if err := LoadTasks(); err != nil {
	fmt.Println("Error loading tasks:", err)
}
	// Initialize the scanner once outside the loop
	scanner := bufio.NewScanner(os.Stdin)

	fmt.Println("Welcom to Task Manager!!!")
	var input string
	for input != "exit" {
		fmt.Print("Enter command: 1) Add 2) Display 3)Delete 4)Complete ")
		
		// Read user command
		scanner.Scan()
		input = scanner.Text()

		if input == "1" {
			var t Task
			t.ID = time.Now().UnixMilli()
			fmt.Println("Enter Task details: ")

			fmt.Println("Enter task name:")
			// Read full task name line
			scanner.Scan()
			t.Name = scanner.Text()

			fmt.Println("Enter Description")
			// Read full description line
			scanner.Scan()
			t.Description = scanner.Text()

			t.Finished = false
			Add_Task(t)
		} else if input == "2" {
			fmt.Println("All Tasks: ")
			fmt.Println(Tasks)
		} else if input == "3" {
			var tt string
			fmt.Println("Delete Task by telling name: ")
			scanner.Scan()
			tt=scanner.Text()
			Delete_Task(tt)
		} else if input == "4" {
			var tt string
			fmt.Println("Complete Task by telling name: ")
			scanner.Scan()
			tt=scanner.Text()
			Completed_Tasks(tt)
		} else if (input!="exit"){
			fmt.Println("Please enter Approriate Instruction!!!")
		}
	}
	fmt.Println("Program ended")
}