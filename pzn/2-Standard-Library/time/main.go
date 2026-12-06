package main

import (
	"fmt"
	"time"
)

func main() {
	now := time.Now()
	fmt.Println(now)

	fmt.Println(now.Local())
	fmt.Println(now.Year())
	fmt.Println(now.Month())
	fmt.Println(now.Day())
	fmt.Println(now.Hour())
	fmt.Println(now.Minute())
	fmt.Println(now.Second())
	fmt.Println(now.Weekday())

	utc := time.Date(2026, time.December, 6, 10, 30, 0, 0, time.UTC)
	fmt.Println(utc)

	local := time.Date(2026, time.December, 6, 10, 30, 0, 0, time.Local)
	fmt.Println(local)

	now2 := time.Now()
	fmt.Println(now2.Format("2006-01-02"))
	fmt.Println(now2.Format("02/01/2006 15:04:05"))
	fmt.Println(now.Format("Monday, 02 Jan 2006"))
	fmt.Println(now.Format(time.RFC3339))

	parsed, err := time.Parse("2006-01-02", "2026-12-06")
	if err != nil {
		fmt.Println("Error:", err)
	} else {
		fmt.Println("parse1", parsed)
	}

	_, err = time.Parse("2006-01-02", "06-12-2026")
	fmt.Println(err)

	var d time.Duration = 90 * time.Minute
	fmt.Println(d)
	fmt.Println(d.Hours())
	fmt.Println(d.Minutes())

	d2 := 2*time.Hour + 15*time.Second
	fmt.Println(d2)

	var duration time.Duration = 100 * time.Second
	fmt.Println(duration)
	var duration2 time.Duration = 10 * time.Millisecond
	fmt.Println(duration2)

	fmt.Println(duration - duration2)

}
