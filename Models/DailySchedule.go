package Models

import "fmt"

type DailySchedule struct {
	*Schedule
	// ID   uint
	Date string
}

func (daily *DailySchedule) Testtype() {
	fmt.Println(2)
}

func (daily *DailySchedule) Save() {
	fmt.Println(2)
}
