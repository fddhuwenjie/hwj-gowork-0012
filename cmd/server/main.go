package main

import (
	"log"
	"net/http"

	"blindreview/internal/httpapi"
	"blindreview/internal/service"
	"blindreview/internal/store"
)

func main() {
	memStore := store.NewMemoryStore()
	svc := service.NewService(memStore)
	router := httpapi.NewRouter(svc)

	addr := ":8080"
	log.Printf("茶叶审评盲码服务启动，监听 %s", addr)
	if err := http.ListenAndServe(addr, router); err != nil {
		log.Fatalf("服务启动失败: %v", err)
	}
}
