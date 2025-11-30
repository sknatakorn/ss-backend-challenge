package main

import (
	"log"
	"ss-backend-challenge/httpserv"
	"ss-backend-challenge/infrastructure"
)

func main() {
	infrastructure.InitConfig()
	client := infrastructure.ConnectMongo()
	if client == nil {
		log.Fatal("cannot init db")
	}
	httpserv.Run()
}
