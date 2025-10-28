package Models

import "fmt"

func (checklist *Checklist) Constructor() {

}

func (checklist *Checklist) Constructor1(check *Checklist) {
	checklist.Name = check.Name
	checklist.Description = check.Description
}

func (checklist *Checklist) CreateChecklist() (err error) {

	var adapter *DBAdapter
	adapter = adapter.GetInstance()
	
	
	if err = adapter.tx.Create(checklist).Error; 
	err != nil {
		adapter.tx.Rollback()
		fmt.Println("---------------------------------------------")
		fmt.Println("\033[41m", adapter.tx ,"\033[0m")
		
		return err
	}
	return
}
