package main

import (
	"fmt"
	"net/http"
)

// /UPLOAD
func CompareCarsList(w http.ResponseWriter, r *http.Request, id int) {

	if len(compareList) < 2 {
		compareList = append(compareList, id)

	} else if len(compareList) > 1 {
		compareList[1] = id
	}
	fmt.Println(compareList)
	http.Redirect(w, r, "/compare", http.StatusSeeOther)

}

// get car info
func getListCar(id int) Data {

	model, manufacturer, category := getCarData(id)
	car := Data{
		Model:        model,
		Manufacturer: manufacturer,
		Category:     category,
	}

	return car
}

// check if car in compareList to display correct button
func checkList(list []int, id int) bool {
	for _, carId := range list {
		if carId == id {
			return true
		}
	}
	return false
}

func RemoveFromList(carId int) {
	for i, id := range compareList {
		if carId == id {
			compareList = append(compareList[:i], compareList[i+1:]...)
			break
		}
	}

}
func RemoveFromWishList(carId int) {
	for i, id := range wishList {
		if carId == id {
			wishList = append(wishList[:i], wishList[i+1:]...)
			break
		}
	}

}
func AddToWishList(w http.ResponseWriter, r *http.Request, id int) {
	wishList = append(wishList, id)
	http.Redirect(w, r, "/wishlist", http.StatusSeeOther)

}
