package utils

import (
	"gogag/model"
	"strings"
)

func CombineItemsByName(items []model.Item) []model.Item {
	combined := make(map[string]int)
	for _, item := range items {
		name := strings.TrimSpace(item.Name)
		combined[name] += item.Quantity
	}

	result := make([]model.Item, 0, len(combined))
	for name, qty := range combined {
		result = append(result, model.Item{Name: name, Quantity: qty})
	}
	return result
}

// Clean items to keep only name and quantity
func CleanItems(items []model.Item) []model.Item {
	cleaned := make([]model.Item, 0, len(items))
	for _, item := range items {
		cleaned = append(cleaned, model.Item{
			Name:     item.Name,
			Quantity: item.Quantity,
		})
	}
	return cleaned
}

func ParseItems(raw []interface{}) []model.Item {
	items := []model.Item{}
	for _, r := range raw {
		if m, ok := r.(map[string]interface{}); ok {
			name, _ := m["name"].(string)
			qty := 0
			if q, ok := m["quantity"].(float64); ok {
				qty = int(q)
			}
			items = append(items, model.Item{Name: name, Quantity: qty})
		}
	}
	return items
}
