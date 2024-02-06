package main

import (
	"encoding/json"
	"fmt"
)

func GoroutineModels(modelsCh chan []Model) {
	go func() {
		for {
			// Simulate data generation
			bodyBuffer := ApiCall("http://localhost:3000/api/models")

			// Define a slice to hold the CarModel objects
			var carModels []Model

			// Unmarshal the JSON array into a slice of CarModel objects
			err := json.Unmarshal(bodyBuffer, &carModels)
			if err != nil {
				fmt.Println("Error unmarshaling JSON:", err)
				return
			}

			// Send data to the channel
			modelsCh <- carModels
		}
	}()
}

func GoroutineCats(categoriesCh chan []Category) {
	go func() {
		for {
			// Simulate data generation
			bodyBuffer := ApiCall("http://localhost:3000/api/categories")

			// Define a slice to hold the CarModel objects
			var categories []Category

			// Unmarshal the JSON array into a slice of CarModel objects
			err := json.Unmarshal(bodyBuffer, &categories)
			if err != nil {
				fmt.Println("Error unmarshaling JSON:", err)
				return
			}

			// Send data to the channel
			categoriesCh <- categories
		}
	}()
}

func GoroutineMans(manufactsCh chan []Manufacturer) {
	go func() {
		for {
			// Simulate data generation
			bodyBuffer := ApiCall("http://localhost:3000/api/manufacturers")

			// Define a slice to hold the CarModel objects
			var manufacturers []Manufacturer

			// Unmarshal the JSON array into a slice of CarModel objects
			err := json.Unmarshal(bodyBuffer, &manufacturers)
			if err != nil {
				fmt.Println("Error unmarshaling JSON:", err)
				return
			}

			// Send data to the channel
			manufactsCh <- manufacturers
		}
	}()
}
