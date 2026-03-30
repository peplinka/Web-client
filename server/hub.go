package main

import (
    "fmt"
    "net/http"
    "sync"
    
    "github.com/gorilla/websocket"
)

// Hub управляет комнатами и подключениями
type Hub struct {
    rooms      map[string]*Room
    auth       *AuthManager
    Register   chan *Client
    Unregister chan *Client
    Broadcast  chan Message
    mu         sync.RWMutex
}

var upgrader = websocket.Upgrader{
    ReadBufferSize:  1024,
    WriteBufferSize: 1024,
    CheckOrigin: func(r *http.Request) bool {
        return true
    },
}

func NewHub(auth *AuthManager) *Hub {
    return &Hub{
        rooms:      make(map[string]*Room),
        auth:       auth,
        Register:   make(chan *Client, 256),
        Unregister: make(chan *Client, 256),
        Broadcast:  make(chan Message, 256),
    }
}

func (h *Hub) GetOrCreateRoom(name string) *Room {
    h.mu.Lock()
    defer h.mu.Unlock()
    
    room, ok := h.rooms[name]
    if !ok {
        room = NewRoom(name)
        h.rooms[name] = room
    }
    return room
}

func (h *Hub) Run() {
    for {
        select {
        case client := <-h.Register:
            room := h.GetOrCreateRoom(client.roomName)
            room.AddClient(client)
            
            fmt.Printf("🟢 Клиент %s присоединился к комнате %s (всего клиентов: %d)\n", 
                client.username, client.roomName, len(room.clients))
            
            // Уведомление о подключении
            h.Broadcast <- Message{
                Username: "Система",
                Room:     client.roomName,
                Content:  client.username + " присоединился к чату",
                Type:     "join",
            }
            
        case client := <-h.Unregister:
            room := h.GetOrCreateRoom(client.roomName)
            room.RemoveClient(client)
            
            fmt.Printf("🔴 Клиент %s покинул комнату %s (осталось клиентов: %d)\n", 
                client.username, client.roomName, len(room.clients))
            
            // Уведомление об отключении
            h.Broadcast <- Message{
                Username: "Система",
                Room:     client.roomName,
                Content:  client.username + " покинул чат",
                Type:     "leave",
            }
            
        case msg := <-h.Broadcast:
            room := h.GetOrCreateRoom(msg.Room)
            fmt.Printf("📨 Рассылка сообщения в комнату %s (%d клиентов)\n", 
                msg.Room, len(room.clients))
            room.Broadcast(msg)
        }
    }
}

func (h *Hub) HandleWebSocket(w http.ResponseWriter, r *http.Request) {
    fmt.Printf("🔌 Новое WebSocket подключение\n")
    
    token := r.Header.Get("Authorization")
    if token == "" {
        fmt.Printf("❌ Нет токена\n")
        http.Error(w, "Missing authorization", http.StatusUnauthorized)
        return
    }
    
    username, ok := h.auth.GetUsername(token)
    if !ok {
        fmt.Printf("❌ Неверный токен\n")
        http.Error(w, "Invalid token", http.StatusUnauthorized)
        return
    }
    
    fmt.Printf("✅ Токен валиден: %s\n", username)
    
    roomName := r.URL.Query().Get("room")
    if roomName == "" {
        roomName = "general"
    }
    
    conn, err := upgrader.Upgrade(w, r, nil)
    if err != nil {
        fmt.Printf("❌ Ошибка upgrade: %v\n", err)
        return
    }
    
    fmt.Printf("✅ WebSocket upgrade успешен\n")
    
    client := NewClient(conn, username)
    client.roomName = roomName
    h.Register <- client
    
    go client.Read(h)
    go client.Write()
}