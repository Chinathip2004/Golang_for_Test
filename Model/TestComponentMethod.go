package Model

import "fmt"

func (comp *ComponentTest) Create() (err error) {
	fmt.Println("Component")
	
	banner := &BannerTest{
		ImgUrl: "hhh",
		ComponentTest: &ComponentTest{
			Name: "asdasdas",
		},
	}

	var iComponent IComponent = banner
	if err = iComponent.render()
	err != nil{
		return err
	}

	return nil
}