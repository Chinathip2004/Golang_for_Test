package Models

import (
	"fmt"
	"reflect"
)

type Schedule struct {
	ID   uint
	Name string
}

func (schedule *Schedule) TestgetType(dd any) {
	t := reflect.TypeOf(dd)
	if t != nil && t.String() == "*Models.DailySchedule" {
		fmt.Println("------------")
	}
	fmt.Println(t)

}

func (s *Schedule) TesttypeS() {
	fmt.Println(1)
}
