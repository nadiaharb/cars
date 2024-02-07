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
	response, err := http.Get("http://localhost:3000/api/categories/")
	Error(err)
	// Convert *http.Response to []byte
	responseBytes, err := io.ReadAll(response.Body)
	// The caller must close the response body when finished with it
	defer response.Body.Close()
	Error(err)
	// Convert to struct
	var cat []Category
	err = json.Unmarshal(responseBytes, &cat)
	Error(err)

	if terminal {
		fmt.Print("Number of cars in list:\n", len(cat), "\n\n")
	}
	return len(cat)
}

// Range of horsepower in list
func getRangeHp() (int, int) {
	var minhp int = 10000
	var maxhp int
	cmod := make(chan Model)
	for i := 1; i < listlength+1; i++ {
		go getModelInfo(i, cmod)
		model := <-cmod
		if model.Specifications.Horsepower > maxhp {
			maxhp = model.Specifications.Horsepower
		}
		if model.Specifications.Horsepower < minhp {
			minhp = model.Specifications.Horsepower
		}
	}
	if terminal {
		fmt.Print("Min.horsepower: ", minhp, " Max.horsepower: ", maxhp, "\n\n")
	}
	return minhp, maxhp
}

// Filter by category and horsepower
func getListFiltered(filcats []int, filhpfrom int, filhpto int) []Model {
	var filcars []Model
	var filcatsum int
	cmod := make(chan Model)
	// In case no categories are selected
	for i := 0; i < len(filcats); i++ {
		filcatsum += filcats[i]
	}
	if terminal {
		fmt.Println("List of filtered cars:")
	}
	for i := 1; i < listlength+1; i++ {
		go getModelInfo(i, cmod)
		model := <-cmod
		if (slices.Contains(filcats, model.CategoryID) || filcatsum == 0) && (model.Specifications.Horsepower >= filhpfrom || filhpfrom == 0) && (model.Specifications.Horsepower <= filhpto || filhpto == 0) {
			filcars = append(filcars, model)
			if terminal {
				fmt.Print("Car ", i, ": ", model.Name, "\n")
			}
		}
	}
	if terminal {
		fmt.Println()
	}
	return filcars
}

// Search
func getListFind(find string) []Model {
	
	var fcars []Model
	find = strings.ToLower(find)
	
	cmod := make(chan Model)
	cman := make(chan Manufacturer)
	ccat := make(chan Category)
	
	if terminal {
		fmt.Println("List of found cars:")
	}
	
	// Loop all cars
	for i := 1; i < listlength+1; i++ {
		
		// Look in model info
		go getModelInfo(i, cmod)
		model := <-cmod		
		if strings.Contains(strings.ToLower(model.Name), find) || strconv.Itoa(model.Year) == find || strings.Contains(strings.ToLower(model.Specifications.Engine), find) || strconv.Itoa(model.Specifications.Horsepower) == find || strings.Contains(strings.ToLower(model.Specifications.Transmission), find) || strings.Contains(strings.ToLower(model.Specifications.Drivetrain), find) {
			fcars = append(fcars, model)
			if terminal {
				fmt.Print("Car ", i, ": ", model.Name, "\n")
			}
			continue
		}
		// Look in manufacturer info
		go getManufacturerInfo(model.ManufacturerID, cman)
		manufacturer := <-cman
		if strings.Contains(strings.ToLower(manufacturer.Manufacturer), find) || strings.Contains(strings.ToLower(manufacturer.Country), find) || strconv.Itoa(manufacturer.Founded) == find {
			fcars = append(fcars, model)
			if terminal {
				fmt.Print("Car ", i, ": ", model.Name, "\n")
			}
			continue
	}
		// Look in category
		go getCategoryInfo(model.CategoryID, ccat)
	category := <-ccat
		if strings.Contains(strings.ToLower(category.Name), find) {
			fcars = append(fcars, model)
			if terminal {
				fmt.Print("Car ", i, ": ", model.Name, "\n")
			}
		}
	}
	if terminal { fmt.Println() }
	return fcars
}
