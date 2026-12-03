package main

import (
	"books"
	"fmt"
)

func main() {
	catalog := books.GetCatalog()
	for _, book := range books.Catalog.GetAllBooks(catalog) {
		fmt.Println(book)
	}
}
