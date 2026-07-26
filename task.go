package main

type Task struct {
	ID          int64  `json:"id"`
	Name        string `json:"name"`
	Description string `json:"description"`
	Finished    bool   `json:"finished"`
}

var Tasks []Task