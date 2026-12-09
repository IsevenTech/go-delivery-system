package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"strings"
	"time"

	"go-delivery-system/internal/handler"
	"go-delivery-system/internal/repository"
)

func main() {
	var store repository.Orders
	var closeStore func()
	if databaseURL := os.Getenv("DATABASE_URL"); databaseURL != "" {
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		postgres, err := repository.NewPostgresStore(ctx, databaseURL)
		cancel()
		if err != nil {
			log.Fatalf("não foi possível ligar ao PostgreSQL: %v", err)
		}
		store = postgres
		closeStore = postgres.Close
		log.Println("ARMAZENAMENTO ACTIVO: PostgreSQL (DATABASE_URL configurada)")
	} else {
		dataFile := os.Getenv("DATA_FILE")
		if dataFile == "" {
			dataFile = "data/orders.json"
		}
		jsonStore, err := repository.NewOrderStore(dataFile)
		if err != nil {
			log.Fatalf("não foi possível abrir os dados: %v", err)
		}
		store = jsonStore
		log.Println("ARMAZENAMENTO ACTIVO: JSON (DATABASE_URL NÃO configurada)")
	}
	if closeStore != nil {
		defer closeStore()
	}
	orders := &handler.OrderHandler{Store: store}
	mux := http.NewServeMux()
	mux.Handle("/orders", orders)
	mux.HandleFunc("/orders/", func(w http.ResponseWriter, r *http.Request) {
		path := strings.TrimPrefix(r.URL.Path, "/orders/")
		if strings.HasSuffix(path, "/payment") {
			r.SetPathValue("id", strings.TrimSuffix(path, "/payment"))
			orders.UpdatePayment(w, r)
			return
		}
		r.SetPathValue("id", path)
		orders.Update(w, r)
	})
	mux.Handle("/", http.FileServer(http.Dir("./web")))
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}
	addr := ":" + port
	log.Printf("Go Delivery System disponível em http://localhost%s", addr)
	log.Fatal(http.ListenAndServe(addr, logRequests(mux)))
}

func logRequests(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		log.Printf("%s %s", r.Method, r.URL.Path)
		next.ServeHTTP(w, r)
	})
}
