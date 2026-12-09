package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"log"
	"math/rand"
	"net/http"
	"time"
)

func main() {
	id := flag.String("id", "unknown", "id реплики")
	port := flag.Int("port", 0, "порт (0 = случайный)")
	flag.Parse()

	if *port == 0 {
		*port = 10000 + rand.Intn(50000)
	}

	mux := http.NewServeMux()

	// Проверка живости
	mux.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, "ok")
	})

	// Эмуляция полезной работы
	mux.HandleFunc("/work", func(w http.ResponseWriter, r *http.Request) {
		time.Sleep(time.Duration(rand.Intn(200)) * time.Millisecond)
		fmt.Fprintf(w, "реплика %s выполнила работу\n", *id)
	})

	// Метрика нагрузки — контроллер будет её опрашивать для автоскейла
	mux.HandleFunc("/metrics", func(w http.ResponseWriter, r *http.Request) {
		cpu := 10 + rand.Float64()*80 // имитация: 10..90%
		json.NewEncoder(w).Encode(map[string]float64{"cpu": cpu})
	})

	log.Printf("worker %s слушает :%d", *id, *port)
	log.Fatal(http.ListenAndServe(fmt.Sprintf(":%d", *port), mux))
}