package Config

import (
	"fmt"
	"reflect"
)

type Types struct{

}

func(ty *Types) GetType(x any) {
    t := reflect.TypeOf(x)      // ได้ reflect.Type
    fmt.Println(t.String())     // ชื่อชนิดแบบเต็ม เช่น "*mypkg.User"
    fmt.Println(t.Name())       // ชื่อสั้น (ไม่รวมแพ็กเกจ) เช่น "User" (ถ้า pointer จะได้ค่าว่าง)
    fmt.Println(t.PkgPath())    // เส้นทางแพ็กเกจ เช่น "github.com/you/app/mypkg"

    // ถ้าเป็น pointer แล้วอยากได้ชนิดที่ชี้ไปหา
    if t.Kind() == reflect.Ptr {
        te := t.Elem()
        fmt.Println("elem:", te.String()) // "mypkg.User"
    }

    // ทางลัดดูชนิดเป็นสตริง
    fmt.Printf("%T\n", x) // แสดงชนิด runtime ของ x
}