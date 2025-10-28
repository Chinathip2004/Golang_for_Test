package Models

import "albumgolang/Config"

func (d *DailyCheckManage) Save()(err error){

	var adapter *Config.DBAdapter
	adapter = adapter.GetAdapterInstance()

	
	

	if d.Id == 0 {
		if err = adapter.Create(d)
		err != nil{
			return err
		}	
	}else {
		if err = adapter.Save(d)
		err != nil {
			return err
		}
	}

	var cloneDM CloneDM
	cloneDM.Constructor1(d)
	cloneDM.Create()
	return
}

func(d *DailyCheckManage) Validate()(err error){
	return
}

