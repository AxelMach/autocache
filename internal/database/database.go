package database

import (
	"log"
	"os"

	"github.com/jmoiron/sqlx"
	_ "modernc.org/sqlite"
)

var DB *sqlx.DB

type Product struct {
	ID    int64   `db:"id" json:"id"`
	Name  string  `db:"name" json:"name"`
	Price float64 `db:"price" json:"price"`
}

func Connect() {
	if _, err := os.Stat("data"); os.IsNotExist(err) {
		os.Mkdir("data", 0755)
	}

	db, err := sqlx.Open("sqlite", "data/adaptive_cache.db")
	if err != nil {
		log.Fatalf("Gagal membuka database: %v", err)
	}

	if err := db.Ping(); err != nil {
		log.Fatalf("Tidak bisa terhubung ke database: %v", err)
	}

	DB = db
	log.Println("✅ Database terhubung di data/adaptive_cache.db")

	createTable()
}

func createTable() {
	schema := `
	CREATE TABLE IF NOT EXISTS products (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		name TEXT NOT NULL,
		price REAL NOT NULL
	);`
	DB.MustExec(schema)
	log.Println("✅ Tabel products siap digunakan")
}

func GetAllProducts() ([]Product, error) {
	var products []Product
	err := DB.Select(&products, "SELECT * FROM products")
	return products, err
}

func InsertProduct(p Product) error {
	_, err := DB.Exec("INSERT INTO products (name, price) VALUES (?, ?)", p.Name, p.Price)
	return err
}

func UpdateProduct(id string, p Product) error {
	_, err := DB.Exec("UPDATE products SET name=?, price=? WHERE id=?", p.Name, p.Price, id)
	return err
}

func DeleteProduct(id string) error {
	_, err := DB.Exec("DELETE FROM products WHERE id=?", id)
	return err
}
