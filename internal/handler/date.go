package handler

import "time"

const dateLayout = "2006-01-02"

func parseDate(text string) *time.Time {
	date, err := time.Parse(dateLayout, text)
	if err != nil {
		return nil
	}
	return &date
}

func formatDate(date *time.Time) *string {
	if date == nil {
		return nil
	}
	text := date.Format(dateLayout)
	return &text
}
