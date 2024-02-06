package main

import (
	"net/http"
)

type Model struct {
	ID             int    `json:"id"`
	Name           string `json:"name"`
	ManufacturerID int    `json:"manufacturerId"`
	CategoryID     int    `json:"categoryId"`
	Year           int    `json:"year"`
	Specifications struct {
		Engine       string `json:"engine"`
		Horsepower   int    `json:"horsepower"`
		Transmission string `json:"transmission"`
		Drivetrain   string `json:"drivetrain"`
	} `json:"specifications"`
	Image string `json:"image"`
}

type Manufacturer struct {
	ID           int    `json:"id"`
	Manufacturer string `json:"name"`
	Country      string `json:"country"`
	Founded      int    `json:"foundingYear"`
}

type Category struct {
	ID   int    `json:"id"`
	Name string `json:"name"`
}

type Data struct {
	Message string
}

func main() {

	modelsCh := make(chan []Model)
	manufactsCh := make(chan []Manufacturer)

	categoriesCh := make(chan []Category)

	////////////HOME Page All Models///////
	// Start a Goroutine to generate all models
	GoroutineModels(modelsCh)
	// Define the HTTP handler to serve the HTML page
	http.HandleFunc("/", HandleHomePage(modelsCh))
	/////////////////Categories All ////////////////
	GoroutineCats(categoriesCh)
	// Handle requests to the categories endpoint
	http.HandleFunc("/categories", HandleCatsPage(categoriesCh))
	/////////////////Manufacs All ////////////////
	GoroutineMans(manufactsCh)
	// Define the HTTP handler to serve the HTML page
	http.HandleFunc("/manufacturers", HandleManPage(manufactsCh))

	// Handle requests to the car/id  endpoint
	http.HandleFunc("/car/", func(w http.ResponseWriter, r *http.Request) {

		id := GetId(r.URL.Path)
		url := "http://localhost:3000/api/models/" + id

		model := GetModelInfo(url)

		DisplayCar(w, r, model)
	})

	// Handle requests to the manufacturer/id  endpoint
	http.HandleFunc("/manufacturer/", func(w http.ResponseWriter, r *http.Request) {

		id := GetId(r.URL.Path)
		url := "http://localhost:3000/api/manufacturers/" + id

		model := GetModelInfo(url)
		//render HTML
		DisplayCar(w, r, model)
	})
	// Handle requests to the category/id  endpoint
	http.HandleFunc("/category/", func(w http.ResponseWriter, r *http.Request) {

		id := GetId(r.URL.Path)
		url := "http://localhost:3000/api/categories/" + id

		model := GetModelInfo(url)
		//render HTML
		DisplayCar(w, r, model)
	})

	//run server
	Server()

}
