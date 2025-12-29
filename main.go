package main

import (
	"finish1/scanner"
	"finish1/todo"
)

func main() {
	todoList := todo.NewList()

	scanner := scanner.NewScanner(todoList)

	scanner.Start()
}
