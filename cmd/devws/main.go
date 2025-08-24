// A minimal local WebSocket receiver for testing on Mac.
// It logs incoming frames and pretty prints JSON envelopes.
// Run this in one terminal:  go run ./cmd/devws
// Then set ServerURL in config.Default() to ws://127.0.0.1:8080/stream
package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"

	"github.com/gorilla/websocket"
)

var upgrader = websocket.Upgrader{
	CheckOrigin: func(r *http.Request) bool { return true },
}

type Envelope struct {
	Type string          `json:"type"`
	Body json.RawMessage `json:"body"`
}

func streamHandler(w http.ResponseWriter, r *http.Request) {
	conn, err := upgrader.Upgrade(w, r, nil)
	if err != nil {
		log.Println("upgrade err:", err)
		return
	}
	defer conn.Close()
	log.Println("client connected")

	for {
		_, data, err := conn.ReadMessage()
		if err != nil {
			log.Println("read err:", err)
			return
		}
		var env Envelope
		if err := json.Unmarshal(data, &env); err != nil {
			log.Printf("raw: %s\n", string(data))
			log.Println("unmarshal err:", err)
			continue
		}
		pretty, _ := json.MarshalIndent(&env, "", "  ")
		fmt.Println(string(pretty))
	}
}

func main() {
	http.HandleFunc("/stream", streamHandler)
	log.Println("listening on :8080")
	log.Fatal(http.ListenAndServe(":8080", nil))
}
