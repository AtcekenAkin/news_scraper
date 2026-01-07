package cmd

import (
	"bufio"
	"fmt"
	"haber_scraper/scraper"
	"os"
	"strings"

	"github.com/fatih/color"
	"github.com/spf13/cobra"
)

var rootCmd = &cobra.Command{
	Use:   "Haber Scraper",
	Short: "Haber Scraper CLI ",
	Run: func(cmd *cobra.Command, args []string) {
		mainMenu()
	},
}

func mainMenu() {
	reader := bufio.NewReader(os.Stdin)
	for {
		color.Cyan("Haber Scraper'a Hoşgeldiniz!")
		color.Green("Lütfen bir site seçin:")
		color.Yellow("1. Hacker News")
		color.Yellow("2. ShiftDelete")
		color.Yellow("3. Log.com.tr")
		color.Red("Çıkmak için 4 yazın")
		fmt.Print("Seçiniziz:")

		input, _ := reader.ReadString('\n')
		input = strings.TrimSpace(input)

		if input == "4" {
			color.Red("Çıkış yapılıyor...")
			break
		}

		atlaDate := strings.Contains(input, "-date")
		atlaDescription := strings.Contains(input, "-desc")

		if strings.HasPrefix(input, "1") {
			scraper.Scrape("Hacker News", "https://thehackernews.com", ".body-post", ".home-title", ".home-desc", ".h-datetime", atlaDate, atlaDescription)
		} else if strings.HasPrefix(input, "2") {
			scraper.Scrape("ShiftDelete", "https://shiftdelete.net", ".td-module-container", ".entry-title", ".td-excerpt", "time.td-module-date", atlaDate, atlaDescription)
		} else if strings.HasPrefix(input, "3") {
			scraper.Scrape("Log", "https://www.log.com.tr/", "article", "h2", ".excerpt", "date, updated", atlaDate, atlaDescription)
		}
	}
}

func Execute() {
	if err := rootCmd.Execute(); err != nil {
		fmt.Println(err)
		os.Exit(1)
	}
}
