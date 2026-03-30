package main

import (
    "bufio"
    "encoding/json"
    "flag"
    "fmt"
    "log"
    "net/http"
    "os"
    "strings"

    "time"

    "github.com/gorilla/websocket"
)

// Message — структура сообщения (должна совпадать с сервером)
type Message struct {
    Username string `json:"username"`
    Room     string `json:"room"`
    Content  string `json:"content"`
    Type     string `json:"type"`
}

// AuthResponse — ответ от /auth
type AuthResponse struct {
    Success bool   `json:"success"`
    Token   string `json:"token"`
    Message string `json:"message"`
}

func main() {
    // Флаги командной строки
    server := flag.String("server", "ws://localhost:8080", "Адрес сервера")
    room := flag.String("room", "general", "Имя комнаты")
    username := flag.String("username", "", "Ваше имя пользователя")
    flag.Parse()
    
    if *username == "" {
        fmt.Print("Введите ваше имя: ")
        scanner := bufio.NewScanner(os.Stdin)
        scanner.Scan()
        *username = scanner.Text()
    }
    
    // Шаг 1: Получение токена
    token, err := authenticate("http://localhost:8080/auth", *username)
    if err != nil {
        log.Fatalf("❌ Ошибка аутентификации: %v", err)
    }
    fmt.Printf("✅ Токен получен: %s...\n", token[:16])
    
    // Шаг 2: Подключение к WebSocket
    wsURL := fmt.Sprintf("%s/ws?room=%s", *server, *room)
    conn, _, err := websocket.DefaultDialer.Dial(wsURL, http.Header{
        "Authorization": []string{token},
    })
    if err != nil {
        log.Fatalf("❌ Ошибка подключения: %v", err)
    }
    defer conn.Close()
    
    fmt.Printf("🔗 Подключено к комнате '%s'\n", *room)
    fmt.Println("📝 Введите сообщение и нажмите Enter. Для выхода: /quit")
    
    // Канал для сигнала завершения
    done := make(chan bool) 
      // Горутина для чтения сообщений от сервера
    go func() {
        defer func() {
            done <- true
        }()
        
        for {
            var msg Message
            err := conn.ReadJSON(&msg)
            if err != nil {
                if websocket.IsUnexpectedCloseError(err, websocket.CloseGoingAway, websocket.CloseAbnormalClosure) {
                    log.Printf("⚠️  Соединение закрыто: %v", err)
                }
                return
            }
            
            // Форматированный вывод
            switch msg.Type {
            case "join":
                fmt.Printf("\n🟢 %s\n", msg.Content)
            case "leave":
                fmt.Printf("\n🔴 %s\n", msg.Content)
            default:
                fmt.Printf("[%s] %s: %s\n", 
                    time.Now().Format("15:04:05"), msg.Username, msg.Content)
            }
            fmt.Print("> ")
        }
    }()
    
   // Чтение ввода пользователя
    scanner := bufio.NewScanner(os.Stdin)
    for scanner.Scan() {
        text := strings.TrimSpace(scanner.Text())
        if text == "/quit" {
            break
        }
        if text == "" {
            continue
        }
        
        msg := Message{
            Username: *username,
            Room:     *room,
            Content:  text,
            Type:     "message",
        }
        
        if err := conn.WriteJSON(msg); err != nil {
            log.Printf("❌ Ошибка отправки: %v", err)
            break
        }
    }
    
    // Корректное завершение
    conn.WriteMessage(websocket.CloseMessage, []byte{})
    conn.Close()
    
    // Ждём завершения горутины чтения
    <-done
    fmt.Println("👋 До свидания!")
}
// authenticate отправляет запрос на получение токена
func authenticate(url, username string) (string, error) {
    reqBody := fmt.Sprintf(`{"username":"%s"}`, username)
    
    resp, err := http.Post(url, "application/json", strings.NewReader(reqBody))
    if err != nil {
        return "", err
    }
    defer resp.Body.Close()
    
    var authResp AuthResponse
    if err := json.NewDecoder(resp.Body).Decode(&authResp); err != nil {
        return "", err
    }
    
    if !authResp.Success {
        return "", fmt.Errorf("auth failed: %s", authResp.Message)
    }
    
    return authResp.Token, nil
}