package model

import (
	"SkincareChecker/internal/model/response"
	"errors"
	"fmt"
	"log"
	"strings"
	"sync"
)

func SearchIngredients(text string) (result response.Response, err error) {
	ingredients := TableIngredient

	if len(ingredients) == 0 {
		log.Fatalf("No ingredients found")
		return response.Response{}, errors.New("No ingredients found")
	}

	found := make(map[string]bool)

	rwMu := sync.RWMutex{}
	rwMu.RLock()
	defer rwMu.RUnlock()

	for _, group := range ingredients {
		for _, word := range group {
			if strings.Contains(strings.ToLower(text), strings.ToLower(word.Name)) {
				found[word.Name] = true
			}
		}
	}

	var list []string
	for word := range found {
		log.Printf("Found ingredient: %s", word)
		list = append(list, word)
	}

	var res string

	if len(list) == 0 {
		res = ""
	} else {
		res = fmt.Sprintf("Найдено: %s", strings.Join(list, ", "))
	}

	resp := response.Response{
		Result: res,
	}
	return resp, nil

}
