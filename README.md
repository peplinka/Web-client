# Console CLI Tool

Консольное приложение на Go для работы с публичным API JSONPlaceholder.

## Функционал

- Загрузка постов с https://jsonplaceholder.typicode.com/posts
- Фильтрация по userID
- Преобразование данных: подсчёт слов, создание превью
- Конкурентная обработка через fan-out/fan-in паттерн

## Сборка и запуск

```bash
# Перейти в папку проекта
cd cli-tool

# Установить зависимости
go mod tidy

# Запуск с параметрами по умолчанию
go run cmd/main.go

# Запуск с фильтрацией по userID=2 и лимитом 20 постов
go run cmd/main.go -limit=20 -filter=2 -words=15

# Просмотр доступных флагов
go run cmd/main.go -help