package main

import (
	"fmt"
	"log"
	"net/http"

	"github.com/gorilla/websocket"
)

var upgrader = websocket.Upgrader{
	ReadBufferSize:  1024,
	WriteBufferSize: 1024,
}

var connections = make(map[*websocket.Conn]bool)

func main() {

	http.HandleFunc("/allchat", func(w http.ResponseWriter, r *http.Request) {
		conn, err := upgrader.Upgrade(w, r, nil)
		if err != nil {
			log.Println(err)
			return
		}

		// fmt.Printf("request", r.)

		connections[conn] = true

		for {
			messageType, message, err := conn.ReadMessage()
			if err != nil {
				log.Println(err)
				break
			}

			fmt.Printf("%s sent: %s, msgType: %d\n", conn.RemoteAddr(), string(message), messageType)

			for c := range connections {
				if err := c.WriteMessage(messageType, message); err != nil {
					log.Println(err)
					break
				}
			}
		}

	})

	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		log.Println("Serving websockets.html")
		http.ServeFile(w, r, "./server/websockets.html")
	})

	http.HandleFunc("/connections", func(w http.ResponseWriter, r *http.Request) {
		for conn := range connections {
			fmt.Fprintf(w, "Connection from %s\n", conn.RemoteAddr())
		}
	})

	http.ListenAndServe("localhost:8080", nil)
	log.Println("Server started on :8080")
}
