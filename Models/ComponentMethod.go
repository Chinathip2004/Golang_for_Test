package Models

import (
	"albumgolang/Config"
	"fmt"
)

func(c *Component) CreateBanner() (err error){
	var adapter *Config.DBAdapter

	adapter = adapter.GetAdapterInstance()
	
	fmt.Println(c.Name)
	if err = adapter.Create(c);
	err != nil {
		return err
	}

	return
}