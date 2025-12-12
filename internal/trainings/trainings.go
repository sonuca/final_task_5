package trainings

import (
	"errors"
	"fmt"
	"github.com/Yandex-Practicum/tracker/internal/personaldata"
	"github.com/Yandex-Practicum/tracker/internal/spentenergy"
	"strconv"
	"strings"
	"time"
)

type Training struct {
	Steps                 int           // количество шагов, проделанных за тренировку
	TrainingType          string        // тип тренировки(бег или ходьба)
	Duration              time.Duration // длительность тренировки
	personaldata.Personal               // встроенная структура
}

// парсит строку с данными
func (t *Training) Parse(datastring string) (err error) {
	// разделяем строку по запятой
	parts := strings.Split(datastring, ",")

	// проверка длины строки
	if len(parts) != 3 {
		return errors.New("string does not contain exactly 3 elements")
	}

	// преобразование первого элемента слайса в int
	steps, err := strconv.Atoi(parts[0]) // преобразование строки в int
	if err != nil {
		return err
	}
	if steps <= 0 {
		return errors.New("number of steps must be a positive number")
	}
	t.Steps = steps
	t.TrainingType = parts[1]

	// преобразование третьего элемента слайса в time.Duration
	duration, err := time.ParseDuration(parts[2])
	if err != nil {
		return err
	}
	if duration <= 0 {
		return errors.New("time must be a positive number")
	}
	t.Duration = duration
	return nil
}

// формирует и возвращает строку с данными о тренировке по ее типу
func (t Training) ActionInfo() (string, error) {
	// подсчет параметров для каждого вида тренирвоки
	if t.Steps <= 0 || t.Duration <= 0 || t.Weight <= 0 || t.Height <= 0 {
		return "", errors.New("некорректные параметры тренировки")
	}

	var calories float64
	var err error
	if t.TrainingType == "Ходьба" {
		calories, err = spentenergy.WalkingSpentCalories(t.Steps, t.Weight, t.Height, t.Duration)
		if err != nil {
			return "", err
		}
	} else if t.TrainingType == "Бег" {
		calories, err = spentenergy.RunningSpentCalories(t.Steps, t.Weight, t.Height, t.Duration)
		if err != nil {
			return "", err
		}
	} else {
		return "", errors.New("неизвестный тип тренировки")
	}

	// дистанция
	distance := spentenergy.Distance(t.Steps, t.Height)

	// средняя скорость
	meanSpeed := spentenergy.MeanSpeed(t.Steps, t.Height, t.Duration)

	// преобразование времени
	duration := t.Duration.Hours()

	// вывод результата
	s := fmt.Sprintf(`Тип тренировки: %s
Длительность: %.2f ч.
Дистанция: %.2f км.
Скорость: %.2f км/ч
Сожгли калорий: %.2f
`, t.TrainingType, duration, distance, meanSpeed, calories)
	return s, nil
}
