package scraper

import (
	"fmt"
	"net/http"
	"path"
	"strings"
	"time"

	"github.com/PuerkitoBio/goquery"
)

const menuURL = "https://www.coop-restaurant.ch/de/restaurantfinder/finderdetailpage.4461.html"

type MenuItem struct {
	Description string
	Category    string
	CategoryNum int
	Dietary     []string
	Price       string
}

type DayMenu struct {
	Date  string
	Items []MenuItem
}

func Fetch() ([]DayMenu, error) {
	client := &http.Client{Timeout: 15 * time.Second}
	resp, err := client.Get(menuURL)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	doc, err := goquery.NewDocumentFromReader(resp.Body)
	if err != nil {
		return nil, err
	}

	var menus []DayMenu
	doc.Find(`table[data-restaurant-menues="day"]`).Each(func(_ int, table *goquery.Selection) {
		date := strings.TrimSpace(table.Find("caption").Text())
		var items []MenuItem

		table.Find("tr.menues__row").Each(func(_ int, row *goquery.Selection) {
			if row.Find("th").Length() > 0 {
				return
			}
			desc := strings.TrimSpace(row.Find(".menues__cell--text").Text())
			price := strings.TrimSpace(row.Find(".menues__price").Text())

			var category string
			var categoryNum int
			var dietary []string

			row.Find(".menues__cell--icons img").Each(func(_ int, img *goquery.Selection) {
				src, _ := img.Attr("src")
				name := strings.TrimSuffix(path.Base(src), ".png")
				switch {
				case name == "vegan":
					dietary = append(dietary, "VEGAN")
				case name == "vegetarisch" || name == "vegetarian":
					dietary = append(dietary, "VEGETARISCH")
				case strings.HasPrefix(name, "mainline"):
					num := strings.TrimPrefix(name, "mainline")
					category = "Menü " + num
					fmt.Sscanf(num, "%d", &categoryNum)
				}
			})

			if desc != "" {
				items = append(items, MenuItem{
					Description: desc,
					Category:    category,
					CategoryNum: categoryNum,
					Dietary:     dietary,
					Price:       price,
				})
			}
		})

		if len(items) > 0 {
			menus = append(menus, DayMenu{Date: date, Items: items})
		}
	})

	return menus, nil
}
