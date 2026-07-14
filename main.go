package main

import (
	"fmt"
	"go_final-project/pkg/api"
	"go_final-project/pkg/db"
	"log"
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
)

const dbFile = "scheduler.db"

func main() {
	fmt.Println("Запускаем сервер")

	schedulerDB, err := db.Open(dbFile)
	if err != nil {
		log.Fatalf("Ошибка открытия БД: %v", err)
	}
	defer schedulerDB.Close()

	r := chi.NewRouter()

	webDir := "./web"
	fiServ := http.FileServer(http.Dir(webDir))
	r.Handle("/*", fiServ)

	api.Init(r, schedulerDB)

	srv := &http.Server{
		Addr:         ":7540",
		Handler:      r,
		ReadTimeout:  5 * time.Second,
		WriteTimeout: 10 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	if err := srv.ListenAndServe(); err != nil {
		log.Fatalf("Ошибка запуска сервера: %v", err)
	}

	fmt.Println("Завершаем работу")
}
