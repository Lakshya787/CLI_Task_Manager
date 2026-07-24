package main

import "fmt"

func main() {
	fmt.Println("Welcom to Task Manager!!!")
    var input string
    for input != "exit" {
        fmt.Print("Enter command: ")
        fmt.Scanln(&input)
        fmt.Println("You entered:", input)
    }

    fmt.Println("Program ended")
}