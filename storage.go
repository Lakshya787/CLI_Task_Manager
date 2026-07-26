package main

import (
	"encoding/json"
	"os"
)

func SaveTasks() error {
    data, err := json.MarshalIndent(Tasks, "", "    ")
    if err != nil {
        return err
    }

    err = os.WriteFile("data/tasks.json", data, 0644)
    return err
}

func LoadTasks() error {
    data, err := os.ReadFile("data/tasks.json")
    if err != nil {
        return err
    }

    err = json.Unmarshal(data, &Tasks)
    return err
}