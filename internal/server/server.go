package server

import (
	"context"
	"fmt"
	"link-checker/internal/handlers"
	"link-checker/internal/storage"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"
)

func StartServer() {
	os.MkdirAll("data", 0755)
	file, err := os.OpenFile("data/linkLists.json", os.O_CREATE, 0666)
	if err != nil {
		fmt.Println("Ошибка чтения json файла")
		return
	}
	defer file.Close()

	storage := storage.NewStorage("data/linkLists.json")
	handlers := handlers.NewHandler(storage)

    server := &http.Server{
        Addr:    ":8080",
        Handler: nil,
    }

	http.HandleFunc("/check-link", handlers.CheckLinks)
	http.HandleFunc("/get-list", handlers.GetList)

	go func ()  {
		server.ListenAndServe()
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit
	log.Println("Получен сигнал завершения")

	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
    defer cancel()

	if err := server.Shutdown(ctx); err != nil {
    	log.Fatalln("Ошибка при завершении сервера: ", err)
    }
    log.Println("Сервер корректно остановлен")
}