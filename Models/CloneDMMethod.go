package Models

import "albumgolang/Config"

func (cloneDM *CloneDM)Constructor(){

}

func (cloneDM *CloneDM)Constructor1(dm *DailyCheckManage){
	cloneDM.RepeatBy = dm.RepeatBy
	cloneDM.DailyCheckManagementId = dm.Id
	cloneDM.CloneTemplateId = dm.TemplateId
}
// Create Clone
func (cloneDM *CloneDM)Create() (err error){
	var adapter *Config.DBAdapter
	adapter = adapter.GetAdapterInstance()

	if err = adapter.Create(cloneDM)
	err != nil{
		return err
	}
	return
}

///
func (cloneDM *CloneDM)CreateDjs()(err error){



	return
}