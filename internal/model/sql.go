package model

import (
	"SkincareChecker/internal/db"
	"log"
	"sync"
)

func FetchIngredients() error {

	sqlStatement := `SELECT id, name FROM neondb.bot.ingredients order by id`

	rows, err := db.DB.Query(sqlStatement)
	if err != nil {
		log.Fatalf("Error fetching ingredients: %v", err)
		return err
	}

	defer rows.Close()

	mu := sync.Mutex{}

	mu.Lock()
	defer mu.Unlock()

	productMap := map[int][]TableIngredients{}

	for rows.Next() {
		var id int
		var name string

		if err := rows.Scan(&id, &name); err != nil {
			log.Fatalf("Rows Scan failed: %v", err)
			return err
		}

		productMap[id] = append(productMap[id], TableIngredients{Id: id, Name: name})
	}

	if err := rows.Err(); err != nil {
		log.Fatalf("Error fetching ingredients: %v", err)
		return err
	}

	TableIngredient = productMap

	log.Printf("Ingredients size: %v", len(productMap))

	return err

}
