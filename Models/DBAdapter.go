package Models

import (
	"context"
	"errors"
	"fmt"
	"sync"

	"gorm.io/gorm"
)

type DBAdapter struct {
	db *gorm.DB
	tx *gorm.DB
	creates []any //เอาไว้เก็บค่าทุกชนิด
    // updates []any
    // deletes []any
	//  inTx bool
}



// instance และ sync.Once สำหรับ singleton
var (
	instance *DBAdapter
	once     sync.Once
)

// NewDBAdapter ใช้ภายใน package เท่านั้น
func newDBAdapter(db *gorm.DB) *DBAdapter {
	return &DBAdapter{db: db}
}

// GetInstance คืน singleton ตัวเดียวของ DBAdapter
func (a *DBAdapter) GetInstance() *DBAdapter {
	if instance == nil {
		panic("DBAdapter instance not initialized. Call InitDBAdapter(db) first.")
	}
	return instance
}



//--------------TestTransaction-------------//

func (a *DBAdapter) StartTransaction() *gorm.DB {
	// เอาไว้เริ่ม transaction แล้วเอาค่าไปไว้ที่ tx
	a.tx = a.db.Begin()
	
	return a.tx
}

func (a *DBAdapter) SingletonTransaction() *gorm.DB {
	if a.tx == nil {
		panic("SingletonTransaction called before StartTransaction")
	}
	return a.tx
}


//----------------------------------------//

// InitDBAdapter ใช้ตอนเปิด connection ครั้งแรก
func InitDBAdapter(db *gorm.DB) {
	once.Do(func() {
		instance = newDBAdapter(db)
	})
}

// เมธอด Create
func (a *DBAdapter) Createwithadapter(ctx context.Context, models ...any) (err error) {
	return a.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		for _, model := range models {
			if model == nil {
				continue
			}
			
			if err = tx.Create(model).Error; err != nil {	
				return err
			}
			
		}
		return nil
	})
}

//---testnewCreate-----//
func (a *DBAdapter) CreateInTx(tx *gorm.DB, models ...any) error {
	if tx == nil { return fmt.Errorf("CreateInTx: tx is nil") }
	for _, m := range models {
		if m == nil { continue }
		if err := tx.Create(m).Error; err != nil { return err }
	}
	return nil
}

//---------------------------------add not save to db---------------------------------------------//

func (u *DBAdapter) Add(m any)    { u.creates = append(u.creates, m) } //เป็นฟังชันที่เก็บค่าไว้แต่ไม่ saveลง db


//-----------------------------------Rollback----------------------------------------------//

func (a *DBAdapter)Begin(ctx context.Context) *gorm.DB {
	return a.db.WithContext(ctx).Begin()
}

func (a *DBAdapter)SavePoint(tx *gorm.DB, name string) error {
	if tx == nil {
		return errors.New("savepoint: tx is nil")
	}
	return tx.SavePoint(name).Error
}

func (a *DBAdapter)RollbackTo(tx *gorm.DB, name string) error {
	if tx == nil {
		return errors.New("RollbackTo: tx is nil")
	}
	return tx.RollbackTo(name).Error
}


func (a *DBAdapter)Rollback(tx *gorm.DB) error {
	if tx == nil {
		return errors.New("Rollback: tx is nil")
	}
	return tx.Rollback().Error
}


// func (u *DBAdapter) SaveChanges() error {
//     tx := u.db.Begin()
//     if tx.Error != nil {
//         return tx.Error
//     }

//     // create
//     for _, m := range u.creates {
//         if err := tx.Create(m).Error; err != nil {
//             tx.Rollback()
//             return err
//         }
//     }
// 	return tx.Commit().Error
// }
