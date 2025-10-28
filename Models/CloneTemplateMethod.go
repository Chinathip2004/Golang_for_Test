package Models

import (
	"albumgolang/Config"
	// "albumgolang/Models"
)

func (clone *CloneTemplate) Constructor() {

}

func (clone *CloneTemplate) Constructor1(t *Template) {
	clone.Name = t.Name
	clone.Description = t.Description
	clone.TemplateId = t.Id
	if t.Checklists !=nil{
	out := make([]CloneChecklist, 0, len(*t.Checklists))
	for _, l := range *t.Checklists{
		out = append(out, CloneChecklist{
			Name: l.Name,
			Description: l.Description,
		})
	}
	clone.CloneChecklists = &out
	}
}

func (clone *CloneTemplate) CreateClone() (err error) {
	var adapter *Config.DBAdapter
	adapter = adapter.GetAdapterInstance()
	
	if err = adapter.Create(clone)
	err != nil {
		return err
	}
	
	return
}

//--------------------Unit Test--------------------//
func (clone *CloneTemplate) CreateCloneUnitTest(db DB) (err error) {
	// var adapter *Config.DBAdapter
	// adapter = adapter.GetAdapterInstance()
	
	if err = db.Create(clone)
	err != nil {
		return err
	}
	
	return
}
