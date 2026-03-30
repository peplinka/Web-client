package main

import (
    "github.com/gorilla/websocket"
)

// Client представляет подключённого пользователя
type Client struct {
    conn     *websocket.Conn
    username string
    roomName string
    send     chan Message
}

// Message — структура сообщения чата
type Message struct {
    Username string `json:"username"`
    Room     string `json:"room"`
    Content  string `json:"content"`
    Type     string `json:"type"`
}

func NewClient(conn *websocket.Conn, username string) *Client {
    return &Client{
        conn:     conn,
        username: username,
        send:     make(chan Message, 256), // УВЕЛИЧЕН БУФЕР!
    }
}

// Read читает входящие сообщения от клиента
func (c *Client) Read(hub *Hub) {
    defer func() {
        hub.Unregister <- c
        c.conn.Close()
    }()
    
    for {
        var msg Message
        err := c.conn.ReadJSON(&msg)
        if err != nil {
            if websocket.IsUnexpectedCloseError(err, websocket.CloseGoingAway, websocket.CloseAbnormalClosure) {
                // Ошибка соединения
            }
            break
        }
        
        msg.Username = c.username
        msg.Room = c.roomName
        hub.Broadcast <- msg
    }
}

// Write отправляет сообщения клиенту
func (c *Client) Write() {
    defer c.conn.Close()
    
    for msg := range c.send {
        if err := c.conn.WriteJSON(msg); err != nil {
            break
        }
    }
}