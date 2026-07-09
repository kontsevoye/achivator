package parser

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"

	"github.com/PuerkitoBio/goquery"
)

type Achievement struct {
	ID   int
	Name string
}

type Employee struct {
	ID   int
	Name string
	Post string
}

func ExtractAchievementIDs(html string) ([]int, error) {
	achievements, err := ExtractAchievements(html)
	if err != nil {
		return nil, err
	}

	ids := make([]int, 0, len(achievements))
	for _, achievement := range achievements {
		ids = append(ids, achievement.ID)
	}

	return ids, nil
}

func ExtractAchievements(html string) ([]Achievement, error) {
	document, err := goquery.NewDocumentFromReader(strings.NewReader(html))
	if err != nil {
		return nil, fmt.Errorf("parse achievements html: %w", err)
	}

	achievements := make([]Achievement, 0)
	var extractErr error
	document.Find(".achieves-dock-item").EachWithBreak(func(_ int, selection *goquery.Selection) bool {
		rawID, ok := selection.Attr("data-id")
		if !ok || rawID == "" {
			extractErr = fmt.Errorf("achievement data-id is required")
			return false
		}

		id, err := strconv.Atoi(strings.TrimSpace(rawID))
		if err != nil {
			extractErr = fmt.Errorf("achievement data-id must be a number")
			return false
		}
		if id < 1 {
			extractErr = fmt.Errorf("achievement data-id must be greater than 0")
			return false
		}

		name := normalizedSelectionText(selection)
		if name == "" {
			name = fmt.Sprintf("Achievement #%d", id)
		}

		achievements = append(achievements, Achievement{ID: id, Name: name})
		return true
	})
	if extractErr != nil {
		return nil, extractErr
	}

	return achievements, nil
}

func ExtractEmployees(html string) ([]Employee, error) {
	document, err := goquery.NewDocumentFromReader(strings.NewReader(html))
	if err != nil {
		return nil, fmt.Errorf("parse employees html: %w", err)
	}

	employees := make([]Employee, 0)
	var extractErr error
	document.Find(".worker-popup-span").EachWithBreak(func(_ int, selection *goquery.Selection) bool {
		rawID, ok := selection.Attr("data-id")
		if !ok || rawID == "" {
			extractErr = fmt.Errorf("employee data-id is required")
			return false
		}

		id, err := strconv.Atoi(strings.TrimSpace(rawID))
		if err != nil {
			extractErr = fmt.Errorf("employee data-id must be a number")
			return false
		}
		if id < 1 {
			extractErr = fmt.Errorf("employee data-id must be greater than 0")
			return false
		}

		name := normalizedSelectionText(selection.Find(".worker-user-name").First())
		if name == "" {
			name = fmt.Sprintf("Employee #%d", id)
		}
		post := normalizeText(selection.Find(".worker-user-post").First().Text())

		employees = append(employees, Employee{ID: id, Name: name, Post: post})
		return true
	})
	if extractErr != nil {
		return nil, extractErr
	}

	return employees, nil
}

var whitespacePattern = regexp.MustCompile(`\s+`)

func normalizeText(value string) string {
	value = strings.ReplaceAll(value, "\u00a0", " ")
	return strings.TrimSpace(whitespacePattern.ReplaceAllString(value, " "))
}

func normalizedSelectionText(selection *goquery.Selection) string {
	selection.Find("br").Each(func(_ int, lineBreak *goquery.Selection) {
		lineBreak.ReplaceWithHtml(" ")
	})

	return normalizeText(selection.Text())
}
