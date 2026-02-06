package server

import (
	"log"
	"net/http"
	"time"

	"github.com/Yandex-Practicum/go1fl-sprint6-final/internal/handlers"
)

// Server представляет структуру нашего HTTP-сервера.
// Содержит логгер и сам http.Server.
type Server struct {
	Logger *log.Logger
	HTTP   *http.Server
}

// NewServer создаёт и настраивает HTTP-сервер.
// Принимает логгер и возвращает экземпляр структуры Server.
func NewServer(logger *log.Logger) *Server {
	// Создаём новый HTTP-мультиплексор (роутер)
	mux := http.NewServeMux()

	// Регистрируем хендлеры
	mux.HandleFunc("/", handlers.IndexHandler)
	mux.HandleFunc("/upload", handlers.UploadHandler)

	// Настраиваем HTTP-сервер с таймаутами и логгером
	httpServer := &http.Server{
		Addr:         ":8080", // порт
		Handler:      mux,     // роутер
		ErrorLog:     logger,  // логгер ошибок сервера
		ReadTimeout:  5 * time.Second,
		WriteTimeout: 10 * time.Second,
		IdleTimeout:  15 * time.Second,
	}

	// Возвращаем ссылку на нашу структуру сервера
	return &Server{
		Logger: logger,
		HTTP:   httpServer,
	}
}
