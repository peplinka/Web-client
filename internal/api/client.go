package api

import (
    "encoding/json"
    "fmt"
    "io"
    "net/http"
    "clinic-cli/internal/model"
)

const BaseURL = "https://jsonplaceholder.typicode.com/posts"

// FetchPosts получает список постов с публичного API
func FetchPosts(limit int) ([]model.Post, error) {
    url := fmt.Sprintf("%s?_limit=%d", BaseURL, limit)
    
    resp, err := http.Get(url)
    if err != nil {
        return nil, fmt.Errorf("HTTP request failed: %w", err)
    }
    defer resp.Body.Close()
    
    if resp.StatusCode != http.StatusOK {
        return nil, fmt.Errorf("API returned status %d", resp.StatusCode)
    }
    
    body, err := io.ReadAll(resp.Body)
    if err != nil {
        return nil, fmt.Errorf("failed to read response: %w", err)
    }
    
    var posts []model.Post
    if err := json.Unmarshal(body, &posts); err != nil {
        return nil, fmt.Errorf("JSON decode failed: %w", err)
    }
    
    return posts, nil
}