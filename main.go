package main

import (
	"go-web-native/config"
	"go-web-native/controllers/categoriescontroller"
	"go-web-native/controllers/homecontroller"
	"go-web-native/controllers/productscontroller"
	"log"
	"net/http"
)

func main() {
	log.Println("web running on port 8080")
	config.ConnectDB()

	// homepage
	http.HandleFunc("/", homecontroller.Welcome)

	// categories
	http.HandleFunc("/categories", categoriescontroller.Index)
	http.HandleFunc("/categories/add", categoriescontroller.Add)
	http.HandleFunc("/categories/edit", categoriescontroller.Edit)
	http.HandleFunc("/categories/delete", categoriescontroller.Delete)

	// products
	http.HandleFunc("/produts", productscontroller.Index)

	http.ListenAndServe(":8080", nil)

}
