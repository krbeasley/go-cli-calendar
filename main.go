package main

import (
	"cal/calendar"
)

func main() {
	currentDate := calendar.GetCurrentDate()
	calendar.PrintCalendar(currentDate)
}
