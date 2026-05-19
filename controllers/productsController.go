package controllers

import (
	"html/template"
	"log"
	"net/http"
	"strconv"
	"terceiro_projeto/models"
)

var temp = template.Must(template.ParseGlob("templates/*.html"))

type ProductController struct{}

func NewProductController() *ProductController {
	return &ProductController{}
}

func (pc *ProductController) Index(w http.ResponseWriter, r *http.Request) {
	productModel := models.NewProductModel()
	products := productModel.GetAllProducts()

	temp.ExecuteTemplate(w, "Index", products)
}

func (pc *ProductController) New(w http.ResponseWriter, r *http.Request) {
	temp.ExecuteTemplate(w, "New", nil)
}

func (pc *ProductController) Insert(w http.ResponseWriter, r *http.Request) {
	if r.Method == "POST" {
		name := r.FormValue("nome")
		description := r.FormValue("descricao")
		price := r.FormValue("preco")
		quantity := r.FormValue("quantidade")

		priceFloat, err := strconv.ParseFloat(price, 64)
		if err != nil {
			log.Println("erro ao converter preco", err.Error())
		}

		quantityInt, err := strconv.Atoi(quantity)
		if err != nil {
			log.Println("erro ao converter quantidade", err.Error())
		}

		productModel := models.NewProductModel()
		productModel.CreateProduct(name, description, priceFloat, quantityInt)
	}
	http.Redirect(w, r, "/", http.StatusMovedPermanently)
}

func (pc *ProductController) Delete(w http.ResponseWriter, r *http.Request) {
	id := r.URL.Query().Get("id")
	
	productModel := models.NewProductModel()
	
	productModel.Delete(id)

	http.Redirect(w, r, "/", http.StatusMovedPermanently)
}

func (pc *ProductController) EditPage(w http.ResponseWriter, r *http.Request) {
	id := r.URL.Query().Get("id")

	productModel := models.NewProductModel()

	product := productModel.GetByID(id)
	
	temp.ExecuteTemplate(w, "Edit", product)
}

func (pc *ProductController) Update(w http.ResponseWriter, r *http.Request) {
	if r.Method == "POST" {
		id := r.FormValue("id")
		name := r.FormValue("nome")
		description := r.FormValue("descricao")
		price := r.FormValue("preco")
		quantity := r.FormValue("quantidade")
		
		priceFloat, err := strconv.ParseFloat(price, 64)
		if err != nil {
			log.Println("erro ao converter preco", err.Error())
		}

		quantityInt, err := strconv.Atoi(quantity)
		if err != nil {
			log.Println("erro ao converter quantidade", err.Error())
		}
		
		productModel := models.NewProductModel()
		productModel.UpdateProductById(id, name, description, priceFloat, quantityInt)
	}
	http.Redirect(w, r, "/", http.StatusMovedPermanently)
}
