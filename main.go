package main

import (
	"encoding/csv"
	"log"
	"os"

	"github.com/gocolly/colly/v2"
)

func main() {
	file, err := os.Create("data.csv")
	if err != nil {
		log.Fatal("Gagal buat file", err)
	}
	defer file.Close()

	writer := csv.NewWriter(file)
	defer writer.Flush()
	writer.Write([]string{"Title", "Price"})

	c := colly.NewCollector(
		colly.AllowedDomains("books.toscrape.com"),
	)

	c.OnHTML("article.product_pod", func(e *colly.HTMLElement) {
		title := e.ChildAttr("h3 a", "title")
		price := e.ChildText("p.price_color")
		writer.Write([]string{title, price})
	})

	c.OnRequest(func(r *colly.Request) {
		log.Println("Scraping:", r.URL.String())
	})

	c.Visit("http://books.toscrape.com/")
	log.Println("Selesai. Cek data.csv")
}
