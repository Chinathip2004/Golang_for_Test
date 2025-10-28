package Config

import (
	"gorm.io/driver/sqlserver"
	"gorm.io/gorm"
)

var GlobalAdapterInstance *gorm.DB

type DBAdapter struct {
}

func (a *DBAdapter) GetAdapterInstance() *DBAdapter {
	if GlobalAdapterInstance == nil {
		dsn := "sqlserver://@127.0.0.1:1433/?database=firstgolang"
		db, err := gorm.Open(sqlserver.Open(dsn), &gorm.Config{})
		if err != nil {
			panic("failed to connect db" + err.Error())
		}
		
		GlobalAdapterInstance = db
	}
	return a
}

func (a *DBAdapter) GetGorm() *gorm.DB {
	a.GetAdapterInstance()
	return GlobalAdapterInstance
}

func (a *DBAdapter) Create(obj any) error {
	if err := GlobalAdapterInstance.Create(obj).Error; err != nil {
		return err
	}
	return nil
}

func (a *DBAdapter) GetById(obj any, id string, include ...string) (err error) {
	q := GlobalAdapterInstance
	for _, p := range include {
		q = q.Preload(p)
	}

	return q.Where("id = ?", id).First(obj).Error
}

// ---------Find---------------//
func (a *DBAdapter) Find(obj any, include ...string) (err error) {
	for _, l := range include {
		GlobalAdapterInstance = GlobalAdapterInstance.Preload(l)
	}
	if err = GlobalAdapterInstance.Find(obj).Error; err != nil {
		return err
	}
	return
}

// --------Where Id--------------//
func (a *DBAdapter) Where(id string, obj any) (err error) {
	if err = GlobalAdapterInstance.Where("id = ?", id).First(obj).Error; err != nil {
		return err
	}
	return
}

// -------------Preload------------//
func (a *DBAdapter) Preload(ss string) (err error) {
	if err = GlobalAdapterInstance.Preload(ss).Error; err != nil {
		return err
	}

	return
}

func (a *DBAdapter) Delete(obj any) (err error) {
	if err = GlobalAdapterInstance.Delete(obj).Error; err != nil {
		return err
	}

	return
}

// -------Save--------//
func (a *DBAdapter) Save(obj any) (err error) {
	if err = GlobalAdapterInstance.Save(obj).Error; err != nil {
		return err
	}
	return
}

var (
	creates []any
)

func (u *DBAdapter) Add(m any) {
	creates = append(creates, m)
}
