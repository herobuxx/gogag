package model

type Item struct {
	Name     string `json:"name"`
	Quantity int    `json:"quantity"`
}

type LatestData struct {
	Weather   map[string]interface{} `json:"weather"`
	Gear      []Item                 `json:"gear"`
	Seeds     []Item                 `json:"seeds"`
	Eggs      []Item                 `json:"eggs"`
	Honey     []Item                 `json:"honey"`
	Cosmetics []Item                 `json:"cosmetics"`
	Timestamp int64                  `json:"timestamp"`
}

var Latest = LatestData{
	Weather:   make(map[string]interface{}),
	Gear:      []Item{},
	Seeds:     []Item{},
	Eggs:      []Item{},
	Honey:     []Item{},
	Cosmetics: []Item{},
	Timestamp: 0,
}
