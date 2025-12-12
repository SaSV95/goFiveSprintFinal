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
		return 0, fmt.Errorf("количество шагов должно быть больше нуля, значение на данный момент %d", steps)
	}
	if weight <= 0 {
		return 0, fmt.Errorf("значение веса должно быть больше нуля, значение на данный момент %.2f", weight)
	}
	if height <= 0 {
		return 0, fmt.Errorf("значение роста должно быть больше нуля, значение на данный момент %.2f", height)
	}
	if duration.Seconds() <= 0 {
		return 0, fmt.Errorf("значение продолжительности должно быть больше нуля, значение на данный момент %.2f секунд", duration.Seconds())
	}
	calcMeanSpeed := MeanSpeed(steps, height, duration)
	durationInMinutes := duration.Minutes()
	calcRunSpCalories := (weight * calcMeanSpeed * durationInMinutes) / minInH
	if calcRunSpCalories <= 0 {
		return 0, fmt.Errorf("ошибка расчета калорий при ходьбе")
	}
	return calcRunSpCalories * walkingCaloriesCoefficient, nil
}

func RunningSpentCalories(steps int, weight, height float64, duration time.Duration) (float64, error) {
	if steps <= 0 {
		return 0, fmt.Errorf("количество шагов должно быть больше нуля, значение на данный момент %d", steps)
	}
	if weight <= 0 {
		return 0, fmt.Errorf("значение веса должно быть больше нуля, значение на данный момент %.2f", weight)
	}
	if height <= 0 {
		return 0, fmt.Errorf("значение роста должно быть больше нуля, значение на данный момент %.2f", height)
	}
	if duration.Seconds() <= 0 {
		return 0, fmt.Errorf("значение продолжительности должно быть больше нуля, значение на данный момент %.2f секунд", duration.Seconds())
	}
	calcMeanSpeed := MeanSpeed(steps, height, duration)
	durationInMinutes := duration.Minutes()
	runCalories := (weight * calcMeanSpeed * durationInMinutes) / minInH
	if runCalories <= 0 {
		return 0, fmt.Errorf("ошибка расчета калорий при беге")
	}
	return runCalories, nil
}

func MeanSpeed(steps int, height float64, duration time.Duration) float64 {
	if duration.Seconds() <= 0 {
		return 0
	}
	calcDistance := Distance(steps, height)
	if calcDistance <= 0 {
		return 0
	}
	return calcDistance / duration.Hours()
}

func Distance(steps int, height float64) float64 {
	calcLenStep := height * stepLengthCoefficient
	distStep := float64(steps) * calcLenStep
	distStepInKm := distStep / mInKm
	return distStepInKm
}
