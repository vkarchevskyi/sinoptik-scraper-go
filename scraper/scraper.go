package scraper

import (
	"fmt"
	"net/http"
	"time"

	"github.com/PuerkitoBio/goquery"
)

const defaultDateFormat = "2006-01-02"
const baseUrl = "https://sinoptik.ua/pohoda"

type Scraper struct {
	city       string
	date       time.Time
	dateFormat string
}

func NewScraper(city string, date time.Time) (*Scraper, error) {
	if city == "" {
		return nil, fmt.Errorf("City name is required")
	}
	if date.IsZero() {
		date = time.Now()
	}

	return &Scraper{
		city: city,
		date: date,
	}, nil
}

func (s *Scraper) GetData() ([]WeatherPeriodData, error) {
	resp, err := http.Get(s.buildUrl())
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	doc, err := goquery.NewDocumentFromReader(resp.Body)
	if err != nil {
		return nil, err
	}

	return parseDocument(doc)
}

func (s *Scraper) buildUrl() string {
	return fmt.Sprintf("%s/%s/%s", baseUrl, s.city, s.date.Format(defaultDateFormat))
}
