package scraper

import (
	"fmt"
	"os"
	"strings"

	"github.com/fatih/color"
	"github.com/gocolly/colly/v2"
)

type News struct {
	Title       string
	Description string
	Date        string
}

func Scrape(siteName, url, itemSec, titleSec, descriptionSec, dateSec string, atlaDate, atlaDescription bool) {
	var results []News
	c := colly.NewCollector()

	c.OnHTML(itemSec, func(e *colly.HTMLElement) {
		title := strings.TrimSpace(e.ChildText(titleSec))
		description := strings.TrimSpace(e.ChildText(descriptionSec))
		date := strings.TrimSpace(e.ChildText(dateSec))

		if title == "" || description == "" {
			return
		}

		results = append(results, News{
			Title:       title,
			Description: description,
			Date:        date,
		})
	})

	c.Visit(url)

	fileName := strings.ToLower(strings.ReplaceAll(siteName, " ", "_")) + ".txt"
	file, _ := os.Create(fileName)
	defer file.Close()

	for i, n := range results {
		file.WriteString(fmt.Sprintf("Başlık: %s\n", n.Title))

		if !atlaDescription {
			file.WriteString(fmt.Sprintf("Açıklama: %s\n", n.Description))
		}

		if !atlaDate {
			file.WriteString(fmt.Sprintf("Tarih: %s\n", n.Date))
		}
		file.WriteString("-------------------------------------\n")

		titlecolor := color.RGB(204, 32, 41)
		titlecolor.Printf(" %d. Haber: %s\n", i+1, n.Title)

		if !atlaDescription {
			color.Cyan("Açıklama: %s", n.Description)
		}

		if !atlaDate {

			color.Green("Tarih: %s", n.Date)
		}

	}
	fmt.Printf("[+] %d adet haber kaydedildi. %s dosyasından erişebilirsiniz.\n", len(results), fileName)
}
