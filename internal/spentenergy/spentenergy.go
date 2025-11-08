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
	if steps <= 0 {
		return 0, fmt.Errorf("number of steps must be positive, got: %d", steps)
	}

	if weight <= 0 {
		return 0, fmt.Errorf("weigth must be positive, got: %.2f", weight)
	}

	if height <= 0 {
		return 0, fmt.Errorf("height must be positive, got: %.2f", height)
	}

	if duration <= 0 {
		return 0, fmt.Errorf("duration must be positive, got: %v", duration)
	}

	meanSpeed := MeanSpeed(steps, height, duration)
	durationInMinutes := duration.Minutes()

	return (weight * meanSpeed * durationInMinutes) / minInH * walkingCaloriesCoefficient, nil
}

func RunningSpentCalories(steps int, weight, height float64, duration time.Duration) (float64, error) {
	if steps <= 0 {
		return 0, fmt.Errorf("number of steps must be positive, got: %d", steps)
	}

	if weight <= 0 {
		return 0, fmt.Errorf("weigth must be positive, got: %.2f", weight)
	}

	if height <= 0 {
		return 0, fmt.Errorf("height must be positive, got: %.2f", height)
	}

	if duration <= 0 {
		return 0, fmt.Errorf("duration must be positive, got: %v", duration)
	}

	meanSpeed := MeanSpeed(steps, height, duration)
	durationInMinutes := duration.Minutes()

	return (weight * meanSpeed * durationInMinutes) / minInH, nil
}

func MeanSpeed(steps int, height float64, duration time.Duration) float64 {
	if duration <= 0 {
		return 0
	}

	distance := Distance(steps, height)
	hours := duration.Hours()

	return distance / hours
}

func Distance(steps int, height float64) float64 {
	stepLength := height * stepLengthCoefficient
	distanceKm := (stepLength * float64(steps)) / mInKm

	return distanceKm
}
