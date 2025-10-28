package Models

type Monthy struct {
	*DailySchedule
}

func (m *Monthy) Testtype() {
	// d := Monthy{
	// 	DailySchedule: &DailySchedule{

	// 		Date: "2025-10-20",
	// 		Schedule: &Schedule{

	// 		},
	// 	},

	// }
	// fmt.Println("------------")
	// fmt.Println(d.ID)   // ✅ เข้าถึง field ของ Schedule ได้ตรงๆ
	// fmt.Println(3)
	m.TesttypeS()

}
