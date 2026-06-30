package main

import (
	"net/http"

	gorillaWS "github.com/gorilla/websocket"
	"github.com/vela-platform/chat-service/internal/delivery/websocket"
)

var upgrader = gorillaWS.Upgrader{
	CheckOrigin: func(r *http.Request) bool { return true },
}

func startWSServer(addr string, handler *websocket.WSEventHandler, hub *websocket.Hub) error {
	mux := http.NewServeMux()
	mux.HandleFunc("/ws", func(w http.ResponseWriter, r *http.Request) {
		conn, err := upgrader.Upgrade(w, r, nil)
		if err != nil {
			http.Error(w, "WebSocket upgrade failed", http.StatusBadRequest)
			return
		}
		client := websocket.NewClient("", hub, conn)
		client.SetEventHandler(handler)
		hub.RegisterClient(client)
		go client.WritePump()
		go client.ReadPump()
	})
	return http.ListenAndServe(addr, mux)
}
