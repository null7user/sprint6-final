package handlers

import (
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"time"

	"github.com/Yandex-Practicum/go1fl-sprint6-final/internal/service"
)

// IndexHandler обрабатывает GET-запрос на корневой эндпоинт /.
// Отправляет пользователю HTML-файл index.html, который находится в корне проекта.
func IndexHandler(w http.ResponseWriter, r *http.Request) {
	// Получаем текущую рабочую директорию
	cwd, err := os.Getwd()
	if err != nil {
		http.Error(w, "Failed to get working directory", http.StatusInternalServerError)
		return
	}

	// Полный путь к index.html в корне проекта
	filePath := filepath.Join(cwd, "index.html")

	// Открываем файл
	file, err := os.Open(filePath)
	if err != nil {
		http.Error(w, "Failed to open index.html", http.StatusInternalServerError)
		return
	}
	defer file.Close()

	// Заголовок Content-Type для HTML
	w.Header().Set("Content-Type", "text/html; charset=utf-8")

	// Копируем содержимое файла в ResponseWriter
	if _, err := io.Copy(w, file); err != nil {
		http.Error(w, "Failed to read index.html", http.StatusInternalServerError)
		return
	}
}

// UploadHandler обрабатывает POST-запрос на эндпоинт /upload.
// Получает файл из формы, конвертирует текст ↔ Морзе и создаёт локальный файл с результатом.
func UploadHandler(w http.ResponseWriter, r *http.Request) {
	// Ограничиваем размер загружаемого файла (например 10MB)
	if err := r.ParseMultipartForm(10 << 20); err != nil {
		http.Error(w, "Failed to parse multipart form", http.StatusInternalServerError)
		return
	}

	// Получаем файл из формы по имени "myFile" (совпадает с name в index.html)
	file, header, err := r.FormFile("myFile")
	if err != nil {
		http.Error(w, "Failed to get file from form", http.StatusInternalServerError)
		return
	}
	defer file.Close()

	// Читаем содержимое файла
	data, err := io.ReadAll(file)
	if err != nil {
		http.Error(w, "Failed to read uploaded file", http.StatusInternalServerError)
		return
	}

	// Конвертируем содержимое с автоопределением текста или Морзе
	converted, err := service.Convert(string(data))
	if err != nil {
		http.Error(w, fmt.Sprintf("Conversion failed: %v", err), http.StatusInternalServerError)
		return
	}

	// Генерируем имя для локального файла
	timestamp := time.Now().UTC().Format("20060102_150405")
	ext := filepath.Ext(header.Filename)
	if ext == "" {
		ext = ".txt"
	}
	resultFileName := fmt.Sprintf("result_%s%s", timestamp, ext)

	// Создаём локальный файл и записываем результат
	if err := os.WriteFile(resultFileName, []byte(converted), 0644); err != nil {
		http.Error(w, fmt.Sprintf("Failed to create result file: %v", err), http.StatusInternalServerError)
		return
	}

	// Возвращаем пользователю результат конверсии
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	w.Write([]byte(converted))
}
