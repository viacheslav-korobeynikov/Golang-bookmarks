package main

import "fmt"

func main() {

	m := map[string]string{
		"Google": "https://www.google.com/",
	}
	fmt.Println(m)
	fmt.Println(m["Google"])
	m["Google"] = "google.com"
	fmt.Println(m)
	m["Yandex"] = "https://ya.ru/"
	fmt.Println(m)
	m["Github"] = "https://github.com/"
	delete(m, "Yandex")
	fmt.Println(m)
}
