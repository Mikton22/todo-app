package scanner

import (
	"finish1/todo"
	"fmt"
)

func printResult(result string) {
	fmt.Println(result)
}

func printPrompt() {
	fmt.Println("Введите команду: ")
}

func printExit() {
	fmt.Println("Завершение работы...")
}

func printAdd(title string) {
	fmt.Println("Задача '" + title + "' успешно добавлена")
	fmt.Println("")
}

func printTasks(tasks map[string]todo.Task) {
	fmt.Println("Ваши задачи:", tasks)
	fmt.Println("")
}

func printDone(title string) {
	fmt.Println("Задача'" + title + "'помечена как выполненная")
	fmt.Println("")
}

func printDel(title string) {
	fmt.Println("Задача'" + title + "'успешно удалена")
	fmt.Println("")
}

func printHelp() {
	fmt.Println("Список команд:")
	fmt.Println("1. help")
	fmt.Println("-- эта команда позволяет узнать доступные команды и их формат")
	fmt.Println("")
	fmt.Println("2. add {заголовок задачи из одного слова} {текст задачи из одного или нескольких слов}")
	fmt.Println("-- эта команда позволяет добавлять новые задачи в список задач")
	fmt.Println("")
	fmt.Println("3. list")
	fmt.Println("-- эта команда позволяет получить полный список всех задач")
	fmt.Println("")
	fmt.Println("4. del {заголовок существующей задачи}")
	fmt.Println("-- эта команда позволяет удалить задачу по её заголовку")
	fmt.Println("")
	fmt.Println("5. done {заголовок существующей задачи}")
	fmt.Println("-- эта команда позволяет отменить задачу как выполненную")
	fmt.Println("")
	fmt.Println("6. events")
	fmt.Println("-- эта команда позволяет получить список всех событий")
	fmt.Println("")
	fmt.Println("7. exit")
	fmt.Println("-- эта команда позволяет завершить выполнение программы")
	fmt.Println("")
	fmt.Println("Пример добавления задачи: add дз сделать домашку по матеше")
}

func printEvents(events []Event) {
	fmt.Println(events)
	fmt.Println("")
}
