package actioninfo

import (
	"fmt"
)

type DataParser interface {
	Parse(string) error
	ActionInfo() (string, error)
}

// принимает слайс строк с данными о тренировках или прогулках и экземпляр одной из структур
func Info(dataset []string, dp DataParser) {
	// Проверка на пустой датасет
	if len(dataset) == 0 {
		fmt.Println("no dataset")
		return
	}

	// преобразование всех значений слайса dataset в цикле
	for _, step := range dataset {
		// парсинг каждого значения
		if err := dp.Parse(step); err != nil {
			fmt.Println(err)
			return
		}
	}

	// информация об активности
	info, err := dp.ActionInfo()
	if err != nil {
		fmt.Println(err)
		return
	}

	fmt.Println(info)
}
