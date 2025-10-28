package Model

import (
	"albumgolang/Config"
	"fmt"
)

type BannerTest struct {
	Id     uint
	ImgUrl string `gorm:"column:img_url;" json:"imgurl"`
	*ComponentTest
}

func (b *BannerTest) render() error {

	fmt.Println(b)
	fmt.Println(b.ImgUrl)
	fmt.Println(b.ComponentTest)
	fmt.Println(b.Name)
	var adapter *Config.DBAdapter
	adapter = adapter.GetAdapterInstance()
	if err := adapter.Create(b); err != nil {
		return err
	}
	return nil
}
