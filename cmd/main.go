package main

import (
	"log"
	"net/http"
	"os"

	"github.com/Yandex-Practicum/go1fl-sprint6-final/internal/server"
)

func main() {
	// Создаём логгер, который пишет в стандартный вывод
	logger := log.New(os.Stdout, "[MORSE-SERVER] ", log.LstdFlags|log.Lshortfile)

	// Создаём сервер с помощью функции NewServer из пакета server
	srv := server.NewServer(logger)

	// Запускаем сервер и логируем любые ошибки уровня Fatal
	logger.Printf("Starting server on %s", srv.HTTP.Addr)
	if err := srv.HTTP.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		logger.Fatalf("Server failed to start: %v", err)
	}
}
