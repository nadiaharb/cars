package main

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"slices"
	"strings"
	"strconv"
)

// Total number of cars in list
func getListLength() int {

	// Read from API
	response, err := http.Get(modelsApi)
	Error(err)
	// Convert *http.Response to []byte
	responseBytes, err := io.ReadAll(response.Body)
	// The caller must close the response body when finished with it
	defer response.Body.Close()
	Error(err)
	// Convert to struct
	var mod []Model
	err = json.Unmarshal(responseBytes, &mod)
	Error(err)

	if terminal {
		fmt.Print("Number of cars in list:\n", len(mod), "\n\n")
	}
	return len(mod)
}

// Filter and search
func getListFiltered(filcats []int, filhpfrom int, filhpto int, find string) []Model {
	
	var fcars []Model
	var filcatsum int
/*	
	lastcategories = filcats
	lasthpmin int
	lasthpmax int
	lastsearch string
*/	
	// Search is not case sensitive
	find = strings.ToLower(find)
	// Channels
	cmod := make(chan Model)
	cman := make(chan Manufacturer)
	ccat := make(chan Category)
		
	if filhpto == 0 { filhpto = 100000 }
	// In case no categories are selected
	for i := 0; i < len(filcats); i++ {
		filcatsum += filcats[i]
	}
	if terminal {
		fmt.Println("List of found cars:")
	}
	
	// Loop all cars
	for i := 1; i < listlength+1; i++ {
		
		// Look in model info
		go getModelInfo(i, cmod)
		model := <-cmod		
		if strings.Contains(strings.ToLower(model.Name), find) || strconv.Itoa(model.Year) == find || strings.Contains(strings.ToLower(model.Specifications.Engine), find) || strconv.Itoa(model.Specifications.Horsepower) == find || strings.Contains(strings.ToLower(model.Specifications.Transmission), find) || strings.Contains(strings.ToLower(model.Specifications.Drivetrain), find) {
			// Check if it matches the filter
			if (slices.Contains(filcats, model.CategoryID) || filcatsum == 0) && (model.Specifications.Horsepower >= filhpfrom || filhpfrom == 0) && (model.Specifications.Horsepower <= filhpto || filhpto == 0) {
				fcars = append(fcars, model)
				if terminal {
					fmt.Print("Car ", i, ": ", model.Name, "\n")
				}
				continue
			}
		}
		// Look in manufacturer info
		go getManufacturerInfo(model.ManufacturerID, cman)
		manufacturer := <-cman
		if strings.Contains(strings.ToLower(manufacturer.Manufacturer), find) || strings.Contains(strings.ToLower(manufacturer.Country), find) || strconv.Itoa(manufacturer.Founded) == find {
			// Check if it matches the filter
			if (slices.Contains(filcats, model.CategoryID) || filcatsum == 0) && (model.Specifications.Horsepower >= filhpfrom || filhpfrom == 0) && (model.Specifications.Horsepower <= filhpto || filhpto == 0) {
				fcars = append(fcars, model)
				if terminal {
					fmt.Print("Car ", i, ": ", model.Name, "\n")
				}
				continue
			}
		}
		// Look in category
		go getCategoryInfo(model.CategoryID, ccat)
	category := <-ccat
		if strings.Contains(strings.ToLower(category.Name), find) {
			// Check if it matches the filter
			if (slices.Contains(filcats, model.CategoryID) || filcatsum == 0) && (model.Specifications.Horsepower >= filhpfrom || filhpfrom == 0) && (model.Specifications.Horsepower <= filhpto || filhpto == 0) {
				fcars = append(fcars, model)
				if terminal {
					fmt.Print("Car ", i, ": ", model.Name, "\n")
				}
				continue
			}
		}
	}
	if terminal { fmt.Println() }
	return fcars
}
