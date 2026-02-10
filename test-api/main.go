package main

import (
	"fmt"
	"net/http"
	"time"
)

func main() {

	// canal := make(chan int)
	// canal <- 15
	// valor := <-canal

	start := time.Now()

	apis := []string{
		"https://management.azure.com",
		"https://dev.azure.com",
		"https://api.github.com",
		"https://outlook.office.com/",
		"https://api.somewhereinternet.com",
		"https://graph.microsoft.com",
	}

	ch := make(chan string)
	for _, api := range apis {
		go checkAPI(api, ch)
	}

	for i := 0; i < len(apis); i++ {
		fmt.Println(<-ch)
	}

	//time.Sleep(5 * time.Second)

	elapsed := time.Since(start)
	fmt.Printf("Total time taken: %f seconds\n", elapsed.Seconds())

}

func checkAPI(api string, ch chan string) {
	if _, err := http.Get(api); err != nil {
		ch <- fmt.Sprintf("Error checking API: %s, error: %v", api, err)
		return
	}
	ch <- fmt.Sprintf("Successfully checked API: %s", api)
	return
}
