package main

import (
	"albumgolang/Config"
	"albumgolang/Models"
	"fmt"

	"albumgolang/Routes"
)

func main() {

	//--------------------------------------------------------//
	var adapter *Config.DBAdapter
	a := adapter.GetGorm()

	fmt.Println("---------------------------------------")

	a.AutoMigrate(&Models.User{},
		&Models.Template{},
		&Models.CloneTemplate{},
		&Models.Checklist{},
		&Models.Component{},
		&Models.Banner{},
		&Models.Em{},
		&Models.DailyCheckManage{},
		&Models.CloneChecklist{},
		&Models.CloneDM{},
	)

	fmt.Println("---------------------------------------")
	r := Routes.SetupRouter()

	r.Run()
	//------------------------------------------------------//

	////////////////////////////////////////////////////////////////
	//pointer
	// 	var h *halo
	// 	// h.UpperLetter(&h.glloo) //& เป็นค่าaddress ของตัวนั้นๆ มั้ง
	// 	fmt.Println(&h)

	// 	var i int = 10

	// 	var iPtr = &i

	// 	var iPtrptr = &iPtr

	// 	println("address of i", &i)
	// 	println("value of i", i)
	// 	println("address of iptr = &i", iPtr)
	// 	println("address of iPtr", &iPtr)
	// 	println("value of iPtrPtr", *iPtr)
	// 	println("address of iPtrPtr", iPtrptr)
	// 	println("value of iPtrPtr", &iPtrptr)
	// 	println("value of iPtrPtr", **iPtrptr)
}
