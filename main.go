package main

import (
	"gin-user-manager/routes"
	"log"
)

func main() {
	r := routes.SetupRouter()

	log.Println("服务器启动在 http://localhost:8081")
	if err := r.Run(":8081"); err != nil {
		log.Fatalf("服务器启动失败: %v", err)
	}
}
