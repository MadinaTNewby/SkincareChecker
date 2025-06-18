package model

type TableIngredients struct {
	Id   int    `json:"id" db:"id"`
	Name string `json:"name" db:"name"`
}

var TableIngredient map[int][]TableIngredients
