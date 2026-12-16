package main

import (
	"bufio"
	"fmt"
	"os"
	"slices"
	"strconv"
	"strings"
)

type Task struct {
	ID    int
	Title string
}

func main() {

	var tasks []Task

	nextID := 1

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
				fmt.Println(task.ID, task.Title)
			}
		case "2":
			fmt.Println("Напиши, свой план:")
			scanner.Scan()
			taskUser := scanner.Text()
			newTask := Task{
				ID:    nextID,
				Title: taskUser,
			}
			tasks = append(tasks, newTask)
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
