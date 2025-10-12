package main

import (
	"encoding/json"
	"net/http"

	"github.com/mehrthur-teste/api.golang.template-one/configs"
	productDto "github.com/mehrthur-teste/api.golang.template-one/internal/dto/product"
	userDto "github.com/mehrthur-teste/api.golang.template-one/internal/dto/user"
	structProduct "github.com/mehrthur-teste/api.golang.template-one/internal/entity/product"
	structUser "github.com/mehrthur-teste/api.golang.template-one/internal/entity/user"
	dbProductInterface "github.com/mehrthur-teste/api.golang.template-one/internal/infra/db/postgres/product"
	dbUserInterface "github.com/mehrthur-teste/api.golang.template-one/internal/infra/db/postgres/user"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

type ProductHandler struct {
	ProductDb dbProductInterface.ProductInterface
}
type UserHandler struct {
	UserDb dbUserInterface.UserInterface
}

func NewProductHandler(db dbProductInterface.ProductInterface) *ProductHandler {
	return &ProductHandler{
		ProductDb: db,
	}
}

func NewUserHandler(db dbUserInterface.UserInterface) *UserHandler {
	return &UserHandler{
		UserDb: db,
	}
}

func (h *ProductHandler) CreateProduct(w http.ResponseWriter, r *http.Request) {
	// Handle product creation
	var product productDto.CreateProductInput
	err := json.NewDecoder(r.Body).Decode(&product)
	if err != nil {
		http.Error(w, "Invalid request body product", http.StatusBadRequest)
		return
	}
	// create product logic here criar use case depois
	p, err := structProduct.NewProduct(product.Name, product.Price)
	if err != nil {
		http.Error(w, "Failed to create product", http.StatusInternalServerError)
		return
	}
	err = h.ProductDb.Create(p)
	if err != nil {
		http.Error(w, "Failed to create product", http.StatusInternalServerError)
		return
	}
	w.WriteHeader(http.StatusCreated)
}

func (h *UserHandler) CreateUser(w http.ResponseWriter, r *http.Request) {
	// Handle user creation
	var user userDto.CreateUserInput
	err := json.NewDecoder(r.Body).Decode(&user)
	if err != nil {
		http.Error(w, "Invalid request body user", http.StatusBadRequest)
		return
	}
	// create user logic here criar use case depois
	u, err := structUser.NewUser(user.Name, user.Email, user.Password)
	if err != nil {
		http.Error(w, "Failed to create user", http.StatusInternalServerError)
		return
	}
	err = h.UserDb.Create(u)
	if err != nil {
		http.Error(w, "Failed to create user", http.StatusInternalServerError)
		return
	}
	w.WriteHeader(http.StatusCreated)
}

func main() {
	// Entry point for the server application
	config, err := configs.LoadConfig(".")
	if err != nil {
		panic("Failed to load config")
	}
	db, err := gorm.Open(sqlite.Open("test.db"), &gorm.Config{})
	if err != nil {
		panic("Failed to connect to database")
	}
	db.AutoMigrate(&structProduct.Product{}, &structUser.User{}) // Add your entities here

	// Initialize repositories and handlers
	productDb := dbProductInterface.NewProduct(db)
	userDb := dbUserInterface.NewUser(db)
	productHandler := NewProductHandler(productDb)
	userHandler := NewUserHandler(userDb)

	http.HandleFunc("/products", productHandler.CreateProduct)
	http.HandleFunc("/users", userHandler.CreateUser)

	// Just to avoid unused variable error
	println(config.Host)
	println(config.Port)
	println(config.DBHost)
	println(config.DBName)
	println(config.DBUser)
	println(config.DBPassword)
	println(config.DBPort)
	println(config.JWTSecret)
	println(config.JWTExpiresIn)
	http.ListenAndServe(":8080", nil)
}
