package main

import (
    "sync"
)

// Room представляет чат-комнату
type Room struct {
    name    string
    clients map[*Client]bool
    mu      sync.RWMutex
}

func NewRoom(name string) *Room {
    return &Room{
        name:    name,
        clients: make(map[*Client]bool),
    }
}

func (r *Room) AddClient(c *Client) {
    r.mu.Lock()
    defer r.mu.Unlock()
    r.clients[c] = true
}

func (r *Room) RemoveClient(c *Client) {
    r.mu.Lock()
    defer r.mu.Unlock()
    delete(r.clients, c)
}

func (r *Room) Broadcast(msg Message) {
    r.mu.RLock()
    defer r.mu.RUnlock()
    
    for client := range r.clients {
        select {
        case client.send <- msg:
            // Успешно отправлено
        default:
            // Канал переполнен — закрываем клиента
            go func(c *Client) {
                c.conn.Close()
            }(client)
        }
    }
}