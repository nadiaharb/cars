package main

import (
	"fmt"
	"net/http"
	"text/template"
)

func HandleHomePage(modelsCh chan []Model) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		// Create a new template
		tmpl := template.Must(template.ParseFiles("templates/base.html", "templates/home.html"))

		// Read data from the channel
		carModels := <-modelsCh

		// Execute the template with the data
		if err := tmpl.Execute(w, carModels); err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
	}
}

func HandleCatsPage(categoriesCh chan []Category) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		// Create a new template
		tmpl := template.Must(template.ParseFiles("templates/base.html", "templates/categories.html"))

		// Read data from the channel
		categories := <-categoriesCh

		// Execute the template with the data
		if err := tmpl.Execute(w, categories); err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
	}
}

func HandleManPage(manufactsCh chan []Manufacturer) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		// Create a new template
		tmpl := template.Must(template.ParseFiles("templates/base.html", "templates/manufacs.html"))

		// Read data from the channel
		categories := <-manufactsCh

		// Execute the template with the data
		if err := tmpl.Execute(w, categories); err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
	}

}

func DisplayCar(w http.ResponseWriter, r *http.Request, car Model) {
	fmt.Println(car)
	// Parse the HTML template
	tmpl, err := template.ParseFiles("templates/base.html", "templates/car.html")
	if err != nil {
		http.Error(w, "Internal Server Error", http.StatusInternalServerError)
		fmt.Println("Error parsing template:", err)
		return
	}

	// Execute the template with the provided data slice
	err = tmpl.Execute(w, car)
	if err != nil {
		http.Error(w, "Internal Server Error", http.StatusInternalServerError)
		fmt.Println("Error executing template:", err)
		return
	}

}
