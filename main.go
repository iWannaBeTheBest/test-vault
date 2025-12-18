package main

import (
	"database/sql"
	"fmt"
	"log"
	"net/http"
	"os"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
	_ "github.com/mattn/go-sqlite3"
)

// TODO структура для задачи
// Добавлен тег binding:"required" для валидации Gin
type TODO struct {
	ID          int       `json:"id"`
	Title       string    `json:"title" binding:"required"`
	Description string    `json:"description"`
	Completed   bool      `json:"completed"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

var db *sql.DB

func main() {

	testenvvault := os.Getenv("TESTENVVAULT")
	fmt.Printf("TESTENVVAULT: %s\n", testenvvault)
	// Инициализация базы данных
	var err error
	db, err = sql.Open("sqlite3", "./todos.db")
	if err != nil {
		log.Fatal("Ошибка подключения к БД:", err)
	}
	defer db.Close()

	// Создание таблицы
	createTable()

	// Настройка Gin
	r := gin.Default()

	// Группировка маршрутов (опционально, но удобно)
	api := r.Group("/api")
	{
		api.GET("/todos", getTodos)
		api.POST("/todos", createTodo)
		api.GET("/todos/:id", getTodoByID)
		api.PUT("/todos/:id", updateTodo)
		api.DELETE("/todos/:id", deleteTodo)
	}

	// Получаем порт
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	fmt.Printf("Сервер запущен на порту %s\n", port)
	// Запуск сервера
	if err := r.Run(":" + port); err != nil {
		log.Fatal("Не удалось запустить сервер:", err)
	}
}

func createTable() {
	query := `
	CREATE TABLE IF NOT EXISTS todos (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		title TEXT NOT NULL,
		description TEXT,
		completed BOOLEAN DEFAULT 0,
		created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
		updated_at DATETIME DEFAULT CURRENT_TIMESTAMP
	)`

	_, err := db.Exec(query)
	if err != nil {
		log.Fatal("Ошибка создания таблицы:", err)
	}
}

// Handlers

func getTodos(c *gin.Context) {
	rows, err := db.Query("SELECT id, title, description, completed, created_at, updated_at FROM todos")
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	defer rows.Close()

	todos := []TODO{}
	for rows.Next() {
		var t TODO
		// Scan работает так же
		err := rows.Scan(&t.ID, &t.Title, &t.Description, &t.Completed, &t.CreatedAt, &t.UpdatedAt)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		todos = append(todos, t)
	}

	c.JSON(http.StatusOK, todos)
}

func createTodo(c *gin.Context) {
	var t TODO
	// ShouldBindJSON автоматически парсит Body и проверяет правила валидации (binding:"required")
	if err := c.ShouldBindJSON(&t); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	result, err := db.Exec(
		"INSERT INTO todos (title, description, completed) VALUES (?, ?, ?)",
		t.Title, t.Description, t.Completed,
	)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	id, _ := result.LastInsertId()
	t.ID = int(id)
	t.CreatedAt = time.Now() // Для корректного отображения в ответе (в БД оно проставится само через DEFAULT)
	t.UpdatedAt = time.Now()

	c.JSON(http.StatusCreated, t)
}

func getTodoByID(c *gin.Context) {
	// Получаем параметр :id из URL автоматически
	id := c.Param("id")

	var t TODO
	err := db.QueryRow(
		"SELECT id, title, description, completed, created_at, updated_at FROM todos WHERE id = ?",
		id,
	).Scan(&t.ID, &t.Title, &t.Description, &t.Completed, &t.CreatedAt, &t.UpdatedAt)

	if err == sql.ErrNoRows {
		c.JSON(http.StatusNotFound, gin.H{"error": "Задача не найдена"})
		return
	}
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, t)
}

func updateTodo(c *gin.Context) {
	id := c.Param("id")
	var t TODO

	if err := c.ShouldBindJSON(&t); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	result, err := db.Exec(
		"UPDATE todos SET title = ?, description = ?, completed = ?, updated_at = CURRENT_TIMESTAMP WHERE id = ?",
		t.Title, t.Description, t.Completed, id,
	)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	rowsAffected, _ := result.RowsAffected()
	if rowsAffected == 0 {
		c.JSON(http.StatusNotFound, gin.H{"error": "Задача не найдена"})
		return
	}

	t.ID, _ = strconv.Atoi(id)
	t.UpdatedAt = time.Now()

	c.JSON(http.StatusOK, t)
}

func deleteTodo(c *gin.Context) {
	id := c.Param("id")

	result, err := db.Exec("DELETE FROM todos WHERE id = ?", id)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	rowsAffected, _ := result.RowsAffected()
	if rowsAffected == 0 {
		c.JSON(http.StatusNotFound, gin.H{"error": "Задача не найдена"})
		return
	}

	// 204 No Content
	c.Status(http.StatusNoContent)
}