# GO_Project

Це мінімальний Go-проєкт з **senior-level структурою**, який містить HTTP-сервер з двома маршрутами: `/` та `/ping`.

---

## 📂 Структура проєкту
```
GO_Project/
├── cmd/
│ └── server/
│ └── main.go # Точка входу
├── internal/
│ └── http/
│ ├── router.go # Маршрути та запуск сервера
│ └── handlers.go # HTTP хендлери
├── go.mod # Go Modules
└── go.sum # Залежності
```

---

## ⚡ Встановлення та запуск

### 1. Клонуємо або переходимо в папку проєкту

```bash
cd path/to/GO_Project
```

### 2. Ініціалізація Go Modules (якщо ще не зроблено)

```bash
go mod tidy
```
### 3. Запуск сервера

```bash
go run cmd/server/main.go
```
### 4. Тестування маршрутів
- Відкрийте браузер або використайте curl для перевірки маршрутів:

```bash
curl http://localhost:8080/
```
# Відповідь: "Hello from root!"

```bash
curl http://localhost:8080/ping
```
# Відповідь: "{"message":"pong"}"

---

### 5. Додавання нових пакетів

Для додавання нових пакетів використовуйте команду:

```bash
go get <package-name>
```

### 6. Поради
Завжди використовуй Go Modules (go mod init + go mod tidy)

Всі HTTP маршрути визначай в internal/http/router.go

Бізнес-логіку розміщуй в internal/service

Доступ до БД/файлів — в internal/repository

Утиліти — в pkg/
---
### 7. Додатково
Додай хендлер у handlers.go

Додай маршрут у router.go

Перезапусти сервер: go run ./cmd/server/main.go



