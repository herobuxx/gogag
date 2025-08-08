package data

import (
	"encoding/json"
	"gogag/model"
	"log"
	"sync"
	"time"

	"gogag/utils"

	"github.com/gorilla/websocket"
)

var Mu sync.RWMutex

type WSMessage struct {
	Type string                 `json:"type"`
	Data map[string]interface{} `json:"data"`
}

func StartWebSocketListener() {
	go func() {
		uri := "wss://ws.growagardenpro.com/"
		for {
			conn, _, err := websocket.DefaultDialer.Dial(uri, nil)
			if err != nil {
				log.Printf("WebSocket connection error: %v. Retrying in 5s...", err)
				time.Sleep(5 * time.Second)
				continue
			}

			log.Println("Connected to WebSocket API.")
			for {
				_, msg, err := conn.ReadMessage()
				if err != nil {
					log.Printf("WebSocket read error: %v. Reconnecting...", err)
					conn.Close()
					break
				}

				var wsMsg WSMessage
				if err := json.Unmarshal(msg, &wsMsg); err != nil {
					log.Printf("JSON unmarshal error: %v", err)
					continue
				}

				if wsMsg.Type != "" {
					Mu.Lock()

					// Update the store
					if data, ok := wsMsg.Data["weather"].(map[string]interface{}); ok {
						model.Latest.Weather = data
					}
					updateItems := func(field string, cleaner func([]model.Item) []model.Item) {
						if arr, ok := wsMsg.Data[field].([]interface{}); ok {
							items := []model.Item{}
							for _, raw := range arr {
								if m, ok := raw.(map[string]interface{}); ok {
									name, _ := m["name"].(string)
									qty := 0
									if v, ok := m["quantity"].(float64); ok {
										qty = int(v)
									}
									items = append(items, model.Item{Name: name, Quantity: qty})
								}
							}
							if cleaner != nil {
								items = cleaner(items)
							}
							switch field {
							case "gear":
								model.Latest.Gear = items
							case "seeds":
								model.Latest.Seeds = items
							case "cosmetics":
								model.Latest.Cosmetics = items
							case "honey":
								model.Latest.Honey = items
							case "eggs":
								model.Latest.Eggs = items
							}
						}
					}

					updateItems("gear", utils.CleanItems)
					updateItems("seeds", utils.CleanItems)
					updateItems("cosmetics", utils.CleanItems)
					updateItems("honey", utils.CleanItems)
					updateItems("eggs", utils.CombineItemsByName)

					model.Latest.Timestamp = time.Now().Unix()
					Mu.Unlock()
				}
			}
		}
	}()
}
