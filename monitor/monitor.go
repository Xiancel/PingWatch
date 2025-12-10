package monitor

import (
	"PingWatch/utils"
	"context"
	"log"
	"sync"
	"time"
)

func InformationOutPut(ctx context.Context, service string) {
	start := time.Now()
	ok, status, err := CheckService(ctx, service)
	end := time.Since(start)
	result := utils.ResultType{
		URL:    service,
		Ok:     ok,
		Status: status,
		Err:    err,
	}
	log.Printf("URL: %s, Time: %v, ConectResult: %t, Status: %d, Err: %v\n", result.URL, end, result.Ok, result.Status, result.Err)
}

func RunMonitor(ctx context.Context, urls []string) {
	var wg sync.WaitGroup
	for _, url := range urls {
		wg.Add(1)
		go func(u string) {
			defer wg.Done()
			InformationOutPut(ctx, u)
		}(url)
	}
	wg.Wait()
}
