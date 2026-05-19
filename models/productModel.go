package models

import (
	"terceiro_projeto/database"
)

type Product struct {
	Id                int
	Name, Description string
	Price             float64
	Quantity          int
}

type ProductModel struct {
}

func NewProductModel() *ProductModel {
	return &ProductModel{}
}

func (pm *ProductModel) GetAllProducts() []Product {
	db := database.ConnectDB()

	selectProducts, err := db.Query("SELECT * FROM products")
	if err != nil {
		panic(err.Error())
	}

	product := Product{}
	products := []Product{}
	for selectProducts.Next() {
		var id, qty int
		var name, description string
		var price float64

		err = selectProducts.Scan(
			&id,
			&name,
			&description,
			&price,
			&qty,
		)
		if err != nil {
			panic(err.Error())
		}

		product.Id = id
		product.Name = name
		product.Description = description
		product.Price = price
		product.Quantity = qty

		products = append(products, product)
	}
	defer db.Close()

	return products
}

func (pm *ProductModel) GetByID(idSearch string) Product {
	db := database.ConnectDB()

	selectProduct, err := db.Query("SELECT * FROM products WHERE id = $1", idSearch)

	if err != nil {
		panic(err.Error())
	}

	product := Product{}
	for selectProduct.Next() {
		var id, qty int
		var name, description string
		var price float64

		err = selectProduct.Scan(
			&id,
			&name,
			&description,
			&price,
			&qty,
		)

		if err != nil {
			panic(err.Error())
		}

		product.Id = id
		product.Name = name
		product.Description = description
		product.Price = price
		product.Quantity = qty
	}

	return product
}

func (pm *ProductModel) CreateProduct(name, description string, price float64, qty int) {
	db := database.ConnectDB()

	insert, err := db.Prepare("INSERT INTO products (name, description, price, qty) VALUES ($1, $2, $3, $4)")

	if err != nil {
		panic(err.Error())
	}

	insert.Exec(name, description, price, qty)

	defer db.Close()
}

func (pm *ProductModel) Delete(id string) {
	db := database.ConnectDB()

	delete, err := db.Prepare("DELETE FROM products WHERE id = $1")

	if err != nil {
		panic(err.Error())
	}

	delete.Exec(id)

	defer db.Close()
}

func (pm *ProductModel) UpdateProductById(id, name, description string, price float64, qty int) {
	db := database.ConnectDB()

	update, err := db.Prepare("UPDATE products SET name = $1, descriptio = $2, price = $3, qty = $4 WHERE id = $5")
	
	if err != nil {
		panic(err.Error())
	}
	
	update.Exec(name, description, price, qty, id)

	defer db.Close()
}
