package spentenergy

import (
	"fmt"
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
		return 0, fmt.Errorf("invalid steps value")
	}

	if weight <= 0 {
		return 0, fmt.Errorf("invalid weight value")
	}

	if height <= 0 {
		return 0, fmt.Errorf("invalid height value")
	}

	if duration <= 0 {
		return 0, fmt.Errorf("invalid duration value")
	}

	averageSpeed := MeanSpeed(steps, height, duration)
	durationInMinutes := duration.Minutes()
	calories := (weight * durationInMinutes * averageSpeed) / float64(minInH)
	result := calories * walkingCaloriesCoefficient

	return result, nil
}

func RunningSpentCalories(steps int, weight, height float64, duration time.Duration) (float64, error) {
	// TODO: реализовать функцию

	if steps <= 0 {
		return 0, fmt.Errorf("invalid steps value")
	}

	if weight <= 0 {
		return 0, fmt.Errorf("invalid weight value")
	}

	if height <= 0 {
		return 0, fmt.Errorf("invalid height value")
	}

	if duration <= 0 {
		return 0, fmt.Errorf("invalid duration value")
	}

	averageSpeed := MeanSpeed(steps, height, duration)
	durationInMinutes := duration.Minutes()
	result := (weight * durationInMinutes * averageSpeed) / float64(minInH)

	return result, nil

}

func MeanSpeed(steps int, height float64, duration time.Duration) float64 {
	// TODO: реализовать функцию
	if steps <= 0 || height <= 0 || duration <= 0 {
		return 0
	}

	dist := Distance(steps, height)
	result := dist / duration.Hours()

	return result
}

func Distance(steps int, height float64) float64 {
	// TODO: реализовать функцию
	if steps <= 0 || height <= 0 {
		return 0
	}

	lenghtStep := height * stepLengthCoefficient
	result := (lenghtStep * float64(steps)) / mInKm

	return result
}
