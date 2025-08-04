package main

import "fmt"

/* Создать приложение, которое сначала выдает меню:
1. Посмотреть закладки
2. Добавить закладку
3. Удалить закладку
4. Выход
При 1 - Выводит закладки
При 2 - Предлагает 2 поля ввода (название и ссылка) и после добавляет значение
При 3 - Ввод названия и удаление
При 4 - Закрывает приложение
*/

func main() {
	fmt.Println("__Приложение для хранения закладок__")
	bookmarks := make(map[string]string)
	for {
		userChoice := showMenu()
		if userChoice == 1 {
			for key, value := range bookmarks {
				fmt.Println(key, value)
			}
		} else if userChoice == 2 {
			siteName, url := addBookmark()
			bookmarks[siteName] = url
		} else if userChoice == 3 {
			deleteBookmark(bookmarks)
			fmt.Println(bookmarks)
		} else if userChoice == 4 {
			break
		}
	}
}

func showMenu() int {
	var userChoice int

	fmt.Println("Выберите нужный пункт меню: ")
	fmt.Println("1. Посмотреть закладки")
	fmt.Println("2. Добавить закладку")
	fmt.Println("3. Удалить закладку")
	fmt.Println("4. Выход")
	fmt.Scan(&userChoice)
	return userChoice
}

func addBookmark() (string, string) {
	var key string
	var value string
	fmt.Println("Введите название сайта")
	fmt.Scan(&key)
	fmt.Println("Введите ссылку сайта")
	fmt.Scan(&value)
	return key, value
}

func deleteBookmark(m map[string]string) map[string]string {
	var key string
	fmt.Println("Введите название сайта")
	fmt.Scan(&key)
	delete(m, key)
	return m
}
