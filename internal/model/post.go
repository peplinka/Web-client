package model

// Post представляет запись из JSONPlaceholder API
type Post struct {
    UserID int    `json:"userId"`
    ID     int    `json:"id"`
    Title  string `json:"title"`
    Body   string `json:"body"`
}

// ProcessedPost — результат обработки поста
type ProcessedPost struct {
    ID        int
    Title     string
    WordCount int
    Preview   string
}