package main

import (
	"fmt"
	"time"

	threadPool "github.com/Ponraaj/threadPool"
)

func main() {
	tp := threadPool.New(2, 10)
	defer tp.Close()

	for i := range 10 {
		tp.AddJob(func() {
			fmt.Printf("Starting Job: %d\n", i+1)
			time.Sleep(1 * time.Second)
			fmt.Printf("Completed Job: %d\n", i+1)
		})
	}

	tp.Wait()
}
