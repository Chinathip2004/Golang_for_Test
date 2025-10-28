package Model

import (
	"albumgolang/Config"
	"fmt"
)

type IComponent interface {
	render() error
}

type ComponentTest struct {
	// implement IComponent
	ID    uint
	Name  string
	Types string `gorm:"column:type;" json:"type"`

	*BannerTest 
}

func (d *ComponentTest) TableName() string {
	return "component_tests"
}

func (com *ComponentTest) render() error {
	fmt.Println("IComponent")
	var adapter *Config.DBAdapter
	adapter = adapter.GetAdapterInstance()

	var err error
	fmt.Println(com)
	if err = adapter.Create(com); err != nil {
		fmt.Println("failed")
		fmt.Println(err.Error())
		return err
	} else {
		fmt.Println(com.Types)
	}

	return nil
}
