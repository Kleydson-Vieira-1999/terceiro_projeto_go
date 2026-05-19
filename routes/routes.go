package routes

import (
	"net/http"
	"terceiro_projeto/controllers"
)

func Setup() *http.ServeMux {
	mux := http.NewServeMux()

	productController := controllers.NewProductController()

	mux.HandleFunc("/", productController.Index)
	mux.HandleFunc("/new", productController.New)
	mux.HandleFunc("/insert", productController.Insert)
	mux.HandleFunc("/delete", productController.Delete)
	mux.HandleFunc("/edit", productController.EditPage)
	mux.HandleFunc("/update", productController.Update)

	return mux
}
