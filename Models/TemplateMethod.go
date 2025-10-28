package Models

import (
	"albumgolang/Config"
	"errors"

	// "context"
	"fmt"

	"gorm.io/gorm"
	// "fmt"
)

// Change function name to Save not Create
func (t *Template) Save(templateParameter *Template) (err error) {
	var clone *CloneTemplate

	var adapter *DBAdapter
	adapter = adapter.GetInstance()

	adapter.StartTransaction()

	//CreateTemplate
	s := append([]Checklist(nil), *templateParameter.Checklists...)
	// clear(*templateParameter.Checklists)
	*templateParameter.Checklists = nil

	if err = adapter.tx.Create(templateParameter).Error; err != nil {
		// tx.db.Rollback()

		fmt.Println("test")
		fmt.Println("\033[41m Entered Rollback \033[0m")
		return err
	}

	templateParameter.Checklists = &s

	// // CreateClonetemplate
	if err = clone.CreateClone(); err != nil {
		return err
	}

	//CreateChecklistMethod
	for i, l := range s {
		l.Constructor1(&s[i])
		s[i].TemplateId = templateParameter.Id
		if err = s[i].CreateChecklist(); err != nil {

			return err
		}
	}
	adapter.tx.Commit()
	return
}

func (t *Template) CreateTemp(temp *Template) (err error) {
	var adapter *Config.DBAdapter
	db := adapter.GetAdapterInstance()

	if temp.Id == 0 {
		if temp.Name == "" {
			err = errors.New("Name is Require")
			return err
		}
		if err = db.Create(temp); err != nil {
			return err

		}
	} else {
		if err = db.Save(temp); err != nil {
			return err
		}
		if temp.Checklists != nil {
			db.Save(temp.Checklists)
		}
	}

	var clone CloneTemplate
	clone.Constructor1(temp)
	clone.CreateClone()

	return
}

func (t *Template) GetByIdTemp(temp *Template, i string) (err error) {
	var adapter *Config.DBAdapter
	adapter = adapter.GetAdapterInstance()

	if err = adapter.GetById(temp, i, "Checklists"); err != nil {

		return err
	}

	return
}

func (t *Template) Duplicate(tempParameter *Template) (err error) {
	var adapter *Config.DBAdapter
	adapter = adapter.GetAdapterInstance()

	s := append([]Checklist(nil), *tempParameter.Checklists...)
	// clear(*templateParameter.Checklists)
	*tempParameter.Checklists = nil
	tempParameter.Name = ""
	tempParameter.Description = ""

	for i, l := range s {
		l.Constructor1(&s[i])
		s[i].TemplateId = tempParameter.Id
		tempParameter.Id = 0
		s[i].Id = 0
		adapter.Add(tempParameter)
	}
	tempParameter.Checklists = &s
	return nil

}

func (t *Template) DeleteTemp(tem *Template) (err error) {
	//เดี๋ยวจะโยน templateเข้ามาใน parameter
	var adapter *Config.DBAdapter
	adapter = adapter.GetAdapterInstance()

	// s := append([]Checklist(nil), *tem.Checklists...)
	// *tem.Checklists = nil
	for i, _ := range *tem.Checklists {
		adapter.Delete(&(*tem.Checklists)[i])
	}
	if err = adapter.Delete(tem); err != nil {
		return err
	}

	// if err = adapter.Delete(tem.Checklists,"template_id"); err != nil {
	// 	return err
	// }else{
	// 	adapter.Delete(tem,"id")
	// }

	// for _, l := range s {
	// 	l.TemplateId = tem.Id
	// 	if err = adapter.Delete(s); err != nil {
	// 		return err
	// 	}

	// }
	// t.Checklists = &s
	return
}

func (t *Template) Test(data interface{}) {

}

///////////////////////////////Test////////////////////////////////////////////////////

func (t *Template) Savetest(templateParameter *Template) (err error) {
	s := append([]Checklist(nil), *templateParameter.Checklists...)
	*templateParameter.Checklists = nil

	// ✅ ครอบทั้งหมดด้วย Transaction เดียว
	err = Config.DB.Transaction(func(tx *gorm.DB) error {
		// 1. สร้าง template แม่
		if err := tx.Create(templateParameter).Error; err != nil {
			return fmt.Errorf("create template failed: %w", err)
		}

		// 2. สร้าง checklist ทั้งหมด
		for i := range s {
			s[i].Constructor1(&s[i])
			s[i].TemplateId = templateParameter.Id
			if err := tx.Create(&s[i]).Error; err != nil {
				return fmt.Errorf("create checklist #%d failed: %w", i, err)
			}
		}

		return nil // ✅ commit อัตโนมัติ
	})

	if err != nil {
		// ❌ error ใด ๆ จะ rollback อัตโนมัติ
		fmt.Println("Rollback transaction:", err)
		return err
	}

	// ✅ ถ้าไม่มี error → commit เรียบร้อย
	return nil
}

// ---------------------Unit test-------------------------//
type DB interface {
	Create(v any) error
	Save(v any) error
}

func (t *Template) CreateUnit(temp *Template, db DB) (err error) {
	// var adapter *Config.DBAdapter
	// db := adapter.GetAdapterInstance()

	if temp.Id == 0 {
		if err = db.Create(temp); err != nil {
			return err

		} else {

			if err = db.Save(temp); err != nil {
				return err
			}
			if temp.Checklists != nil {
				db.Save(temp.Checklists)
			}
		}
	}

	var clone CloneTemplate
	clone.Constructor1(temp)
	clone.CreateCloneUnitTest(db)

	return
}
