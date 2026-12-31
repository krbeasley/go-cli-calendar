package main

import (
	"fmt"
	"math"
	"os"
	"strings"
	"time"
)

const (
	COL_WIDTH    = 4
	CALENDAR_W   = (7 * COL_WIDTH) - 1
	Reset        = "\033[0m"
	BlackOnWhite = "\033[30;47m"
)

type Date struct {
	Day      int
	Month    int
	Year     int
	MonthStr string
}

func main() {
	currentDate := getCurrentDate()

	printTitleLines(currentDate)
	printCalendar(currentDate)
}

func printCalendar(currDate Date) {
	// print first row
	daysInMonth := time.Date(currDate.Year, time.Now().Month()+1, 0, 0, 0, 0, 0, time.UTC).Day()
	firstWeekday := time.Date(currDate.Year, time.Now().Month(), 1, 0, 0, 0, 0, time.UTC).Weekday()

	daysPrinted := printCalendarWeek(firstWeekday, 1, daysInMonth, currDate.Day)
	daysRemaining := daysInMonth - daysPrinted

	for {
		if daysRemaining <= 0 {
			break
		}

		lastPrintCount := printCalendarWeek(time.Sunday, daysPrinted+1, daysInMonth, currDate.Day)
		daysPrinted += lastPrintCount
		daysRemaining -= lastPrintCount
	}
}

func printCalendarWeek(startWeekday time.Weekday, startDate int, maxDays int, currDay int) int {
	daysPrinted := 0

	date := startDate
	for i := range 7 {
		if i < int(startWeekday) || date > maxDays {
			fmt.Print("    ")
		} else {
			var printStr string

			if date < 10 {
				printStr = fmt.Sprintf("0%d", date)
			} else {
				printStr = fmt.Sprintf("%d", date)
			}

			if date == currDay {
				fmt.Printf(" %s%s%s ", BlackOnWhite, printStr, Reset)
			} else {
				fmt.Printf(" %s ", printStr)
			}

			date++
			daysPrinted++
		}

	}
	fmt.Print("\n")

	return daysPrinted
}

func printTitleLines(currDate Date) {
	title := fmt.Sprintf("%s %d", currDate.MonthStr, currDate.Year)
	titleLen := len(title) + 2

	decor1Len := math.Floor(float64((CALENDAR_W - titleLen) / 2))
	fullTitleLen := int(2*decor1Len) + titleLen
	var decor2Len int

	if CALENDAR_W > fullTitleLen {
		decor2Len = int(decor1Len + 1)
	} else {
		decor2Len = int(decor1Len)
	}

	decor1 := fmt.Sprint(strings.Repeat("=", int(decor1Len)))
	decor2 := fmt.Sprint(strings.Repeat("=", decor2Len))

	fmt.Printf("%s %s %s\n", decor1, title, decor2)
	fmt.Println("SUN MON TUE WED THU FRI SAT ")
}

func getCurrentDate() Date {
	loc, err := time.LoadLocation("America/Chicago")
	if err != nil {
		fmt.Println("Error getting timezone")
		os.Exit(1)
	}

	year, month, day := time.Now().In(loc).Date()

	return Date{
		Day:      day,
		Month:    int(month),
		Year:     year,
		MonthStr: getMonthString(int(month)),
	}
}

func getMonthString(month int) string {
	var ret string

	switch month {
	case 1:
		ret = "January"
	case 2:
		ret = "Febrary"
	case 3:
		ret = "March"
	case 4:
		ret = "April"
	case 5:
		ret = "May"
	case 6:
		ret = "June"
	case 7:
		ret = "July"
	case 8:
		ret = "August"
	case 9:
		ret = "September"
	case 10:
		ret = "October"
	case 11:
		ret = "November"
	case 12:
		ret = "December"
	}

	return ret
}
