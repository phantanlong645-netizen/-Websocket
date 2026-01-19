package main

import "log"

type Hub struct {
	clients map[*Client]bool

	broadcast chan []byte

	register chan *Client

	unregister chan *Client
}

func newHub() *Hub {
	log.Printf("一个集线器创建了")
	return &Hub{
		broadcast:  make(chan []byte),
		register:   make(chan *Client),
		unregister: make(chan *Client),
		clients:    make(map[*Client]bool),
	}

}

func (h *Hub) run() {
	log.Printf("集线器在持续监听")
	for {
		select {
		case client := <-h.register:
			log.Printf("检测到有新用户来了")
			h.clients[client] = true

		case client := <-h.unregister:
			log.Printf("用户走了 给它注销了")
			_, ok := h.clients[client]
			if ok {
				delete(h.clients, client)
				close(client.send)
			}
		case message := <-h.broadcast:
			log.Printf("检测到有新消息")

			for client := range h.clients {
				select {
				case client.send <- message:
				default:
					close(client.send)
					delete(h.clients, client)
				}
			}
		}
	}

}
