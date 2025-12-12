package personaldata

import "fmt"

type Personal struct {
	Name   string  // имя пользователя
	Weight float64 // вес пользователя
	Height float64 // рост пользователя
}

func (p Personal) Print() {
	fmt.Printf(`Имя: %s
Вес: %.2f кг.
Рост: %.2f м.
`, p.Name, p.Weight, p.Height)
}
