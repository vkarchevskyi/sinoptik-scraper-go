package scraper

import (
	"fmt"
	"strings"
	"unicode/utf8"

	"github.com/PuerkitoBio/goquery"
)

const timePeriodQuantity = 8

const (
	Description = iota
	Temperature
	FeelsLike
	Pressure
	Humidity
	Wind
	PrecipitationProbability
)

func parseDocument(doc *goquery.Document) ([]WeatherPeriodData, error) {
	periodData := make([]WeatherPeriodData, 0, timePeriodQuantity)
	for _, node := range doc.Find("table > thead > tr:last-child > td").Nodes {
		time, err := goquery.NewDocumentFromNode(node).Html()
		if err != nil {
			return nil, err
		}
		periodData = append(periodData, WeatherPeriodData{Time: time})
	}

	for dataIndex, node := range doc.Find("table > tbody > tr").Nodes {
		for timeIndex, childNode := range goquery.NewDocumentFromNode(node).Children().Nodes {
			selection := goquery.NewDocumentFromNode(childNode)
			value, err := getPropertyValue(selection, dataIndex)
			if err != nil {
				return nil, err
			}
			if periodData[timeIndex].Data == nil {
				periodData[timeIndex].Data = &WeatherData{}
			}
			periodData[timeIndex].Data.SetByIndex(dataIndex, value)
		}
	}

	return periodData, nil
}

func getPropertyValue(selection *goquery.Document, index int) (string, error) {
	value, err := findValueByIndex(selection, index)
	if err != nil {
		return "", err
	}

	if index == Temperature || index == FeelsLike {
		value = trimLastChar(value)
	}
	if index == PrecipitationProbability && value == "-" {
		value = "0"
	}

	return value, nil
}

func findValueByIndex(selection *goquery.Document, index int) (string, error) {
	if index != 0 {
		return selection.Text(), nil
	}

	value, exists := selection.Find("div[aria-label]").First().Attr("aria-label")
	if !exists {
		return "", fmt.Errorf("aria-label attribute not found")
	}
	return strings.ReplaceAll(value, "\n", " "), nil
}

func trimLastChar(s string) string {
	_, size := utf8.DecodeLastRuneInString(s)
	return s[:len(s)-size]
}
