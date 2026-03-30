package pipeline

import (
    "strings"
    "sync"
    "clinic-cli/internal/model"
)

// Process запускает pipeline обработки постов с fan-out/fan-in
func Process(posts []model.Post, filterUserID int, wordLimit int) []model.ProcessedPost {
    // Каналы для передачи данных между этапами
    input := make(chan model.Post, len(posts))
    intermediate := make(chan model.Post, len(posts))
    output := make(chan model.ProcessedPost, len(posts))
    
    var wg sync.WaitGroup
    
    // ========== ЭТАП 1: Фильтрация (Fan-out) ==========
    // Запускаем 3 воркера для параллельной фильтрации
    for i := 0; i < 3; i++ {
        wg.Add(1)
        go func() {
            defer wg.Done()
            for post := range input {
                // Применяем фильтр по userID (если задан)
                if filterUserID == 0 || post.UserID == filterUserID {
                    intermediate <- post
                }
            }
        }()
    }
    
    // Отправляем данные во входной канал
    go func() {
        for _, p := range posts {
            input <- p
        }
        close(input) // Сигнал: больше данных не будет
        wg.Wait()    // Ждём завершения всех воркеров
        close(intermediate)
    }()
    
    // ========== ЭТАП 2: Преобразование (Fan-in) ==========
    // Один воркер собирает результаты и преобразует их
    go func() {
        for post := range intermediate {
            processed := transformPost(post, wordLimit)
            output <- processed
        }
        close(output)
    }()
    
    // Сбор результатов
    var results []model.ProcessedPost
    for result := range output {
        results = append(results, result)
    }
    
    return results
}

// transformPost преобразует пост в формат для вывода
func transformPost(p model.Post, wordLimit int) model.ProcessedPost {
    words := strings.Fields(p.Body)
    preview := p.Body
    if len(words) > wordLimit {
        preview = strings.Join(words[:wordLimit], " ") + "..."
    }
    
    return model.ProcessedPost{
        ID:        p.ID,
        Title:     p.Title,
        WordCount: len(words),
        Preview:   preview,
    }
}