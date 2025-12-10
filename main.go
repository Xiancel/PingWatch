package main

import (
	"PingWatch/monitor"
	"PingWatch/utils"
	"context"
	"log"
	"os"
	"time"
)

func main() {
	file, err := os.OpenFile("app.log", os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0644)
	if err != nil {
		log.Fatal(err)
	}
	defer file.Close()

	log.SetOutput(file)

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	urls, err := utils.LoadUrls("urls.txt")
	if err != nil {
		return
	}
	
	monitor.RunMonitor(ctx, urls)

}
