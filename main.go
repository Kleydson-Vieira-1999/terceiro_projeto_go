package main

import (
	"net/http"
	"terceiro_projeto/routes"
)

func main() {
	router := routes.Setup()
	http.ListenAndServe(":8000", router)
}
