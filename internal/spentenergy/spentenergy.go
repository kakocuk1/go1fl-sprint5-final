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

func WalkingSpentCalories(steps int, weight, height float64, duration time.Duration) (float64, error) { // возвращает количество калорий, потраченных при ходьбе
	if steps <= 0 || weight <= 0 || height <= 0 || duration <= 0 {
		return 0, errors.New("incorrect input parameters")
	}

	speed := MeanSpeed(steps, height, duration) // средняя скорость
	durationInMinutes := duration.Minutes()

	calories := (weight * speed * durationInMinutes) / minInH
	calories *= walkingCaloriesCoefficient
	return calories, nil
}

func RunningSpentCalories(steps int, weight, height float64, duration time.Duration) (float64, error) { // возвращает количество калорий, потраченных при беге
	if steps <= 0 || weight <= 0 || height <= 0 || duration <= 0 {
		return 0, errors.New("incorrect input parameters")
	}

	speed := MeanSpeed(steps, height, duration) // средняя скорость
	durationInMinutes := duration.Minutes()

	calories := (weight * speed * durationInMinutes) / minInH
	return calories, nil
}

func MeanSpeed(steps int, height float64, duration time.Duration) float64 { // функция возвращает среднюю скорость.
	if steps <= 0 || duration <= 0 {
		return 0
	}
	distance := Distance(steps, height)
	hours := duration.Hours()
	if hours <= 0 {
		return 0
	}
	return distance / hours
}

func Distance(steps int, height float64) float64 { // функция принимает количество шагов и рост пользователя в метрах, а возвращает дистанцию в километрах.
	if steps <= 0 || height <= 0 {
		return 0
	}

	stepLength := height * stepLengthCoefficient  // оба во float
	distanceMeters := float64(steps) * stepLength // целочисленные steps переводим во float64 чтобы умножать на нецелое

	return distanceMeters / mInKm
}
