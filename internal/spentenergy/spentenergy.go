package spentenergy

import (
	"errors"
	"time"
)

// Основные константы, необходимые для расчетов.
const (
	mInKm                      = 1000 // количество метров в километре.
	minInH                     = 60   // количество минут в часе.
	stepLengthCoefficient      = 0.45 // коэффициент для расчета длины шага на основе роста.
	walkingCaloriesCoefficient = 0.5  // коэффициент для расчета калорий при ходьбе.
)

// возвращает количество калорий, потраченных при ходьбе и ошибку
func WalkingSpentCalories(steps int, weight, height float64, duration time.Duration) (float64, error) {
	// проверка входных параметров на корректность
	if steps <= 0 {
		return 0, errors.New("steps must be greater than 0")
	}
	if weight <= 0 {
		return 0, errors.New("weight must be greater than 0")
	}
	if height <= 0 {
		return 0, errors.New("height must be greater than 0")
	}
	if duration <= 0 {
		return 0, errors.New("duration must be greater than 0")
	}

	// рассчет количества калорий при ходьбе
	minutes := duration.Minutes()
	return ((weight * MeanSpeed(steps, height, duration) * minutes) / minInH) * walkingCaloriesCoefficient, nil
}

// возвращает количество калорий, потраченных при беге и ошибку
func RunningSpentCalories(steps int, weight, height float64, duration time.Duration) (float64, error) {
	// проверка входных параметров на корректность
	if steps <= 0 {
		return 0, errors.New("steps must be greater than 0")
	}
	if weight <= 0 {
		return 0, errors.New("weight must be greater than 0")
	}
	if height <= 0 {
		return 0, errors.New("height must be greater than 0")
	}
	if duration <= 0 {
		return 0, errors.New("duration must be greater than 0")
	}

	// рассчет количества калорий при беге
	minutes := duration.Minutes()
	return (weight * MeanSpeed(steps, height, duration) * minutes) / minInH, nil
}

// возвращает среднюю скорость
func MeanSpeed(steps int, height float64, duration time.Duration) float64 {
	// проверить, что продолжительность duration больше 0
	if duration <= 0 {
		return 0
	}

	// вычисление средней скорости
	hours := duration.Hours()
	if hours == 0 {
		return 0
	}
	return Distance(steps, height) / hours
}

// возвращает дистанцию в километрах
func Distance(steps int, height float64) float64 {
	// рассчет длины шага
	stepLength := height * stepLengthCoefficient

	// вычисление дистанции в метрах
	distanceM := float64(steps) * stepLength

	// дистанция в километрах
	return distanceM / mInKm
}
