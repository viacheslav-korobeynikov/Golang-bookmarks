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

type bookmarkMap = map[string]string

func main() {
	fmt.Println("__Приложение для хранения закладок__")
	bookmarks := make(bookmarkMap)
Menu:
	for {
		userChoice := showMenu()
		switch userChoice {
		case 1:
			showBookmark(bookmarks)
		case 2:
			addBookmark(bookmarks)
		case 3:
			deleteBookmark(bookmarks)
		case 4:
			break Menu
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

func addBookmark(bookmarks bookmarkMap) bookmarkMap {
	var key string
	var value string
	fmt.Println("Введите название сайта")
	fmt.Scan(&key)
	fmt.Println("Введите ссылку сайта")
	fmt.Scan(&value)
	bookmarks[key] = value
	return bookmarks
}

func deleteBookmark(m bookmarkMap) bookmarkMap {
	var key string
	fmt.Println("Введите название сайта")
	fmt.Scan(&key)
	delete(m, key)
	return m
}

func showBookmark(bookmarks bookmarkMap) {
	if len(bookmarks) == 0 {
		fmt.Println("Список закладок пуст")
	}
	for key, value := range bookmarks {
		fmt.Println(key, ":", value)
	}
}
