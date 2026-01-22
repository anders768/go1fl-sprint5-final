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

func WalkingSpentCalories(steps int, weight, height float64, duration time.Duration) (float64, error) {
	// TODO: реализовать функцию
	if steps <= 0 {
		return 0, errors.New("неположительное число шагов")
	}
	if weight <= 0 {
		return 0, errors.New("неположительный вес")
	}
	if height <= 0 {
		return 0, errors.New("неположительный рост")
	}
	if duration <= 0 {
		return 0, errors.New("неположительный интервал")
	}

	mSpeed := MeanSpeed(steps, height, duration)                                   // скорость (средняя) в километрах в час, float64
	durMinutes := duration.Minutes()                                               // длительность в минутах (исп. метод Minutes()), float64
	calories := weight * mSpeed * durMinutes / minInH * walkingCaloriesCoefficient // количество потраченных калорий, float64
	return calories, nil                                                           // возвращаем их и ошибку (вернее, её отсутствие - nil)
}

func RunningSpentCalories(steps int, weight, height float64, duration time.Duration) (float64, error) {
	// TODO: реализовать функцию
	if steps <= 0 {
		return 0, errors.New("неположительное число шагов")
	}
	if weight <= 0 {
		return 0, errors.New("неположительный вес")
	}
	if height <= 0 {
		return 0, errors.New("неположительный рост")
	}
	if duration <= 0 {
		return 0, errors.New("неположительный интервал")
	}

	mSpeed := MeanSpeed(steps, height, duration)      // скорость (средняя) в километрах в час, float64
	durMinutes := duration.Minutes()                  // длительность в минутах (исп. метод Minutes()), float64
	calories := weight * mSpeed * durMinutes / minInH // количество потраченных калорий, float64
	return calories, nil                              // возвращаем их и ошибку (вернее, её отсутствие - nil)
}

func MeanSpeed(steps int, height float64, duration time.Duration) float64 {
	// TODO: реализовать функцию
	if duration <= 0 {
		return 0 // возвращаем ноль, если длительность не больше ноля
	}

	way := Distance(steps, height) // дистанция в километрах, float64
	durHours := duration.Hours()   // длительность в часах (исп. метод Hours()), float64
	return way / durHours          // возвращаем среднюю скорость в километрах в час, float64
}

func Distance(steps int, height float64) float64 {
	// TODO: реализовать функцию
	stepLength := height * stepLengthCoefficient // длина шага в метрах, float64
	return float64(steps) * stepLength / mInKm   // возврат дистанции в километрах, float64
}
