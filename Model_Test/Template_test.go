package Model_test

import (
	"reflect"
	"testing"

	"albumgolang/Config"
	"albumgolang/Models"

	"bou.ke/monkey"
	"github.com/stretchr/testify/assert"
)

func TestCreateTemp_Monkey_NoDB(t *testing.T) {
	calledCreate, calledSave := 0, 0
	// กันไม่ให้ไปเปิด SQL Server จริง
	patchGet := monkey.PatchInstanceMethod(
		reflect.TypeOf((*Config.DBAdapter)(nil)),
		"GetAdapterInstance",
		//Mock function for Test
		func(*Config.DBAdapter) *Config.DBAdapter {
			return &Config.DBAdapter{}
		},
	)

	//When Test end back to Default
	defer patchGet.Unpatch()

	// Create
	patchCreate := monkey.PatchInstanceMethod(
		reflect.TypeOf((*Config.DBAdapter)(nil)),
		"Create",
		func(_ *Config.DBAdapter, obj any) error {
			calledCreate++
			return nil
		},
	)
	defer patchCreate.Unpatch()

	// ทำให้ Save เป็น no-op และนับครั้ง
	patchSave := monkey.PatchInstanceMethod(
		reflect.TypeOf((*Config.DBAdapter)(nil)),
		"Save",
		func(_ *Config.DBAdapter, obj any) error {
			calledSave++
			return nil
		},
	)
	defer patchSave.Unpatch()

	//กัน เผื่อฟังชันที่เรา Test มีการใช้ DBAdapter.Create อีก
	monkey.PatchInstanceMethod(
		reflect.TypeOf(&Models.CloneTemplate{}),
		"CreateClone",
		func(_ *Models.CloneTemplate) error { return nil },
	)

	// Mock Data
	temp := &Models.Template{
		Id:     0,
		Name: "Test",
		Description: "Unit test",
		Checklists: &[]Models.Checklist{
			{Name: "Task", Description: "UT", TemplateId: 2},
			{Name: "Task 2", Description: "UT"},
		},
	}
	
	var template *Models.Template
	err := template.CreateTemp(temp)
	assert.NoError(t, err)

	//Create
	if calledCreate != 1 {
		assert.GreaterOrEqual(t, calledCreate, 1, "Create should be called at least once")
	}

	//Save
	if temp.Id != 0 {
		if temp.Checklists != nil {
			assert.GreaterOrEqual(t, calledSave, 2, "Save should be called at least once")
		} else {
			assert.GreaterOrEqual(t, calledSave, 1, "Save should be called at least once")
		}

	}
}
