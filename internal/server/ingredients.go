package server

import (
	"SkincareChecker/internal/model"
	"errors"
	"fmt"
	"log"
)

func GetAll(req string) (string, error) {

	if len(req) == 0 {
		log.Fatalf("Text must not be empty: %v", len(req))
		return "", errors.New("Text must not be empty.")
	}

	matches, err := model.SearchIngredients(req)
	if err != nil {
		log.Fatalf("Error searching ingredients: %v", err)
		return "", errors.New("Error searching ingredients.")
	}

	return fmt.Sprintf("Ваш продукт комедогенен: %v", matches.Result), nil
}
