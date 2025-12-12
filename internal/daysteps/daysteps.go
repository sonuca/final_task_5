package daysteps

import (
	"errors"
	"fmt"
	"github.com/Yandex-Practicum/tracker/internal/personaldata"
	"github.com/Yandex-Practicum/tracker/internal/spentenergy"
	"strconv"
	"strings"
	"time"
)

type DaySteps struct {
	Steps                 int           // количество шагов
	Duration              time.Duration // длительность прогулки
	personaldata.Personal               // встроенная структура
}

// парсит строку с данными
func (ds *DaySteps) Parse(datastring string) (err error) {
	// разделяем строку по запятой
	parts := strings.Split(datastring, ",")
	// проверка длины строки
	if len(parts) != 2 {
		return errors.New("string does not contain exactly 2 elements")
	}

	// преобразование первого элемента слайса в int
	steps, err := strconv.Atoi(parts[0])
	if err != nil {
		return err
	}
	if steps <= 0 {
		return errors.New("number of steps must be a positive number")
	}
	ds.Steps = steps

	// преобразование второго элемента слайса в time.Duration
	duration, err := time.ParseDuration(parts[1])
	if err != nil {
		return err
	}
	if duration <= 0 {
		return errors.New("time must be a positive number")
	}
	ds.Duration = duration
	return nil
}

// формирует и возвращает строку с данными о прогулке
func (ds DaySteps) ActionInfo() (string, error) {
	// дистанция
	distance := spentenergy.Distance(ds.Steps, ds.Height)

	// рассчет количества калорий
	calories, err := spentenergy.WalkingSpentCalories(ds.Steps, ds.Weight, ds.Height, ds.Duration)
	if err != nil {
		return "", err
	}
	// вывод результата
	s := fmt.Sprintf(`Количество шагов: %d.
Дистанция составила %.2f км.
Вы сожгли %.2f ккал.
`, ds.Steps, distance, calories)
	return s, nil
}
