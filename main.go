package main

import (
	"bufio"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"slices"
	"strconv"
	"strings"
)

type Task struct {
	ID    int
	Title string
	Done  bool
}

func main() {

	const file = "data.json"

	tasks, err := loadTasks(file)
	if err != nil {
		fmt.Println("Ошибка загрузки:", err)
		return
	}

	nextID := 1

	for _, task := range tasks {
		if task.ID >= nextID {
			nextID = task.ID + 1
		}
	}

	scanner := bufio.NewScanner(os.Stdin)

	for {
		mainMenu()

		if !scanner.Scan() {
			if err := scanner.Err(); err != nil {
				fmt.Println("Ошибка чтения:", err)
			}
			return
		}

		choice := scanner.Text()

		switch choice {
		case "1":
			for _, task := range tasks {
				fmt.Printf("ID: %d, Title: %s, Status: %t\n", task.ID, task.Title, task.Done)
			}
		case "2":
			fmt.Println("Напиши, свой план:")
			scanner.Scan()
			taskUser := scanner.Text()
			newTask := Task{
				ID:    nextID,
				Title: taskUser,
				Done:  false,
			}
			tasks = append(tasks, newTask)

			if err := saveTasks(file, tasks); err != nil {
				fmt.Println("Ошибка сохранения:", err)
				return
			}
			fmt.Println("Успешно сохранено!")

			nextID++
		case "3":
			fmt.Println("Напиши ID, удаляемого таска:")
			scanner.Scan()
			inputDel := strings.TrimSpace(scanner.Text())

			deleteID, err := strconv.Atoi(inputDel)
			if err != nil {
				fmt.Println("Ошибка. Введите обязательно число!")
				continue
			}

			found := false
			for i, task := range tasks {
				if task.ID == deleteID {
					tasks = slices.Delete(tasks, i, i+1)
					if err := saveTasks(file, tasks); err != nil {
						fmt.Println("Ошибка сохранения:", err)
						return
					}
					fmt.Println("Задача успешно удалена! (наверное :) )")
					found = true
					break
				}
			}
			if !found {
				fmt.Println("ID не найдено.")
			}
		case "0":
			fmt.Println("See u later! :)")
			return
		}

	}
}

func mainMenu() {
	fmt.Println("<----------------------------->")
	fmt.Println("1. Open list with tusk")
	fmt.Println("2. Add to list a tusk")
	fmt.Println("3. Remove from list a tusk")
	fmt.Println("0. Exit.")
	fmt.Println("<----------------------------->")

}

func loadTasks(filename string) ([]Task, error) {
	data, err := os.ReadFile(filename)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return []Task{}, nil
		}
		return nil, err
	}
	if len(data) == 0 {
		return []Task{}, nil
	}

	var tasks []Task
	if err := json.Unmarshal(data, &tasks); err != nil {
		return nil, err
	}
	return tasks, nil
}

func saveTasks(filename string, tasks []Task) error {
	data, err := json.MarshalIndent(tasks, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(filename, data, 0644)

}
