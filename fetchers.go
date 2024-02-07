package main

import (
	"fmt"
	"slices"
)

// List of all cars
func getListAll() []Model {
	var allcars []Model
	cmod := make(chan Model)
	if terminal {
		fmt.Println("List of all cars:")
	}
	for i := 1; i < listlength+1; i++ {
		go getModelInfo(i, cmod)
		model := <-cmod
		allcars = append(allcars, model)
		if terminal {
			fmt.Print("Car ", i, ": ", model.Name, "\n")
		}
	}
	if terminal {
		fmt.Println()
	}
	return allcars
}

// Complete data for 1 car
func getCarData(id int) (Model, Manufacturer, Category) {
	// Channels
	cmod := make(chan Model)
	cman := make(chan Manufacturer)
	ccat := make(chan Category)

	// Fetch model info
	go getModelInfo(id, cmod)
	model := <-cmod
	if terminal {
		fmt.Print("Model info:\n", model, "\n\n")
	}

	// Fetch manufacturer info
	go getManufacturerInfo(model.ManufacturerID, cman)
	manufacturer := <-cman
	if terminal {
		fmt.Print("Manufacturer info:\n", manufacturer, "\n\n")
	}

	// Fetch category info
	go getCategoryInfo(model.CategoryID, ccat)
	category := <-ccat
	if terminal {
		fmt.Print("Category info:\n", category, "\n\n")
	}

	return model, manufacturer, category
}

// All different appearing categories
func getListCategories() []int {
	cmod := make(chan Model)
	var categories []int // Categories by id
	for i := 1; i < listlength+1; i++ {
		go getModelInfo(i, cmod)
		model := <-cmod
		if !slices.Contains(categories, model.CategoryID) {
			categories = append(categories, model.CategoryID)
		}
	}

	if terminal {
		// List all categories appearing in cars list with name
		ccat := make(chan Category)
		for i := 0; i < len(categories); i++ {
			go getCategoryInfo(categories[i], ccat)
			category := <-ccat
			fmt.Print("Category ID: ", categories[i], " name: ", category.Name, "\n")
		}
		fmt.Println()
	}

	return categories
}
