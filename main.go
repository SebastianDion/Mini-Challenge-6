package main

import (
	"database/sql"
	"fmt"
	"minichallenge/database"
	"minichallenge/models"

	_ "github.com/go-sql-driver/mysql"
)

var (
	db  *sql.DB
	err error
)

func main() {

	db, err = database.StartDb()
	if err != nil {
		panic(err)
	}

	defer db.Close()

	// createProduct()
	// updateProduct()
	// getProductById()
	// createVariant()
	// updateVariantById()
	// deleteVariantById()
	getProductByVariant()

}

func createProduct() {
	product := models.Products{}
	sqlStatement := `INSERT INTO products (name) VALUES (?)`

	result, err := db.Exec(sqlStatement, "Book")
	if err != nil {
		panic(err)
	}

	lastInsertID, err := result.LastInsertId()
	if err != nil {
		panic(err)
	}

	sqlRetrieve := `SELECT * FROM products WHERE id = ?;`

	err = db.QueryRow(sqlRetrieve, lastInsertID).Scan(&product.ID, &product.Name, &product.CreatedAt, &product.UpdatedAt)
	if err != nil {
		panic(err)
	}

	fmt.Printf("New Book data: %+v\n", product)

}

func updateProduct() {

	sqlStatement := `UPDATE products SET name = ? where id = ?;`

	result, err := db.Exec(sqlStatement, "Pencil", 3)
	if err != nil {
		panic(err)
	}

	count, err := result.RowsAffected()
	if err != nil {
		panic(err)
	}

	fmt.Println("Updated data amount: ", count)

}

func getProductById() {
	product := models.Products{}
	sqlStatement := `select * from products where id = ?;`

	err = db.QueryRow(sqlStatement, 3).Scan(&product.ID, &product.Name, &product.CreatedAt, &product.UpdatedAt)
	if err != nil {
		panic(err)
	}

	fmt.Println("Retrieved product", product)

}

func createVariant(){
	variant := models.Variants{}

	sqlStatement := `INSERT INTO variants (variantname, quantity, productid) VALUES (?, ? ,?)`

	result, err := db.Exec(sqlStatement, "Faber Castle", 2, 3 )
	if err != nil {
		panic(err)
	}

	lastInsertID, err := result.LastInsertId()
	if err != nil {
		panic(err)
	}
	sqlRetrieve := `SELECT * FROM variants WHERE id = ?`

	err = db.QueryRow(sqlRetrieve, lastInsertID).Scan(&variant.ID, &variant.VariantName, &variant.Quantity, &variant.ProductId, &variant.CreatedAt, &variant.UpdatedAt)
	if err != nil {
		panic(err)
	}

	fmt.Printf("New Variant data: %+v\n", variant)

}

func updateVariantById() {

	sqlStatement := `UPDATE variants SET variantname = ?, quantity = ? where id = ?;`

	result, err := db.Exec(sqlStatement, "Stabillo", 3, 1)
	if err != nil {
		panic(err)
	}

	count, err := result.RowsAffected()
	if err != nil {
		panic(err)
	}

	fmt.Println("Updated data amount: ", count)

}

func deleteVariantById(){
	sqlStatement := `DELETE from variants WHERE id = ?;`


	result, err := db.Exec(sqlStatement, 1)
	if err != nil {
		panic(err)
	}

	count, err := result.RowsAffected()
	if err != nil {
		panic(err)
	}

	fmt.Println("Deleted variant amount: ", count)
}

func getProductByVariant(){
	rows, err := db.Query(`
		SELECT 
			v.id, v.variantname, v.quantity, v.productid,
			p.id, p.name
		FROM variants v
		JOIN products p ON v.productid = p.id
	`)
	if err != nil {
		panic(err)
	}
	defer rows.Close()

	var results []models.Variants

	for rows.Next() {
		var v models.Variants

		err := rows.Scan(
			&v.ID,
			&v.VariantName,
			&v.Quantity,
			&v.ProductId,
			&v.Product.ID,
			&v.Product.Name,
		)
		if err != nil {
			panic(err)
		}

		results = append(results, v)
	}

	fmt.Println("All variants with product:", results)
}


