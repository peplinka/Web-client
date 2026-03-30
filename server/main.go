package main

import (
    "encoding/json"
    "fmt"
    "log"
    "net/http"
)

// AuthRequest — запрос на регистрацию
type AuthRequest struct {
    Username string `json:"username"`
}

// AuthResponse — ответ с токеном
type AuthResponse struct {
    Success bool   `json:"success"`
    Token   string `json:"token,omitempty"`
    Message string `json:"message,omitempty"`
}

func main() {
    auth := NewAuthManager()
    hub := NewHub(auth)
    
    // Запускаем центральный цикл Hub
    go hub.Run()
    
    // Endpoint для регистрации/получения токена
    http.HandleFunc("/auth", func(w http.ResponseWriter, r *http.Request) {
        if r.Method != "POST" {
            http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
            return
        }
        
        var req AuthRequest
        if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
            json.NewEncoder(w).Encode(AuthResponse{
                Success: false,
                Message: "Invalid request",
            })
            return
        }
        
        if req.Username == "" {
            json.NewEncoder(w).Encode(AuthResponse{
                Success: false,
                Message: "Username is required",
            })
            return
        }
        
        token, err := auth.Register(req.Username)
        if err != nil {
            json.NewEncoder(w).Encode(AuthResponse{
                Success: false,
                Message: "Token generation failed",
            })
            return
        }
        
        json.NewEncoder(w).Encode(AuthResponse{
            Success: true,
            Token:   token,
            Message: fmt.Sprintf("Welcome, %s!", req.Username),
        })
    })
    
    // WebSocket endpoint
    http.HandleFunc("/ws", hub.HandleWebSocket)
    
    // Health check
    http.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
        json.NewEncoder(w).Encode(map[string]string{"status": "ok"})
    })
    
    log.Println("🚀 Chat server started on http://localhost:8080")
    log.Fatal(http.ListenAndServe(":8080", nil))
}