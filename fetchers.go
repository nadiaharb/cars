package main

import (
	"fmt"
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
	
	//Lastcar
	lastcar = id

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
