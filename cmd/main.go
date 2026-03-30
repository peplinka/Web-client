package main

import (
    "flag"
    "fmt"
    "os"
    "strings"  
    
    "clinic-cli/internal/api"      
    "clinic-cli/internal/pipeline" 
    "clinic-cli/internal/model"    
)

func main() {

    limit := flag.Int("limit", 10, "Количество постов для обработки")
    filter := flag.Int("filter", 0, "Фильтр по userID (0 = без фильтра)")
    words := flag.Int("words", 20, "Максимальное количество слов в превью")
    flag.Parse()
    

    fmt.Fprintf(os.Stderr, " Загрузка %d постов...\n", *limit)
    posts, err := api.FetchPosts(*limit)
    if err != nil {
        fmt.Fprintf(os.Stderr, " Ошибка: %v\n", err)
        os.Exit(1)
    }
    fmt.Fprintf(os.Stderr, " Получено %d постов\n", len(posts))

    fmt.Fprintf(os.Stderr, "  Обработка данных (fan-out/fan-in)...\n")
    results := pipeline.Process(posts, *filter, *words)
    

    fmt.Println("\n Результаты:")
    fmt.Println(strings.Repeat("─", 60))  
    
    for _, r := range results {
        fmt.Printf(" ID: %d | UserID: %d\n", r.ID, getOriginalUserID(posts, r.ID))
        fmt.Printf("   Заголовок: %s\n", r.Title)
        fmt.Printf("   Слов: %d | Превью: %s\n", r.WordCount, r.Preview)
        fmt.Println(strings.Repeat("─", 60))
    }
    
    fmt.Fprintf(os.Stderr, "\n Обработано %d записей\n", len(results))
}

// Вспомогательная функция для получения userID из оригинального поста
func getOriginalUserID(posts []model.Post, id int) int { 
    for _, p := range posts {
        if p.ID == id {
            return p.UserID
        }
    }
    return 0
}