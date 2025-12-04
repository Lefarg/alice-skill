package main

import "net/http"

// Главная функция приложения
func main() {
	if err := run(); err != nil {
		panic(err)
	}
}

// Запуск приложения
func run() error {
	// Запуск сервиса для обработки webhook-запросов
	return http.ListenAndServe(`:8080`, http.HandlerFunc(webhook))
}

// Обработчик webhook-запросов
func webhook(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		w.WriteHeader(http.StatusMethodNotAllowed)
		return
	}
	_, _ = w.Write([]byte(`{"status": "ok"}`))
}
