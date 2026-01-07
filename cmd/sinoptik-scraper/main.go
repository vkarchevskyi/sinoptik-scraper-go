package main

import (
	"fmt"
	"time"
	"vkarchevskyi/sinoptik-scraper-go/scraper"
)

func main() {
	scraper, err := scraper.NewScraper("kyiv", time.Now())
	if err != nil {
		fmt.Println("Error:", err)
		return
	}

	data, err := scraper.GetData()
	if err != nil {
		fmt.Println("Error:", err)
		return
	}
	for _, period := range data {
		fmt.Println(period)
	}
}
