package spentcalories

import (
	"fmt"
	"log"
	"strconv"
	"strings"
	"time"
)

// Основные константы, необходимые для расчетов.
const (
	lenStep                    = 0.65 // средняя длина шага.
	mInKm                      = 1000 // количество метров в километре.
	minInH                     = 60   // количество минут в часе.
	stepLengthCoefficient      = 0.45 // коэффициент для расчета длины шага на основе роста.
	walkingCaloriesCoefficient = 0.5  // коэффициент для расчета калорий при ходьбе
)

func parseTraining(data string) (int, string, time.Duration, error) {
	// TODO: реализовать функцию

	elem := strings.Fields(data)

	if len(elem) != 3 {
		return 0, "", 0, fmt.Errorf("invalid format")
	}

	countStep, err := strconv.Atoi(elem[0])
	if err != nil {
		return 0, "", 0, fmt.Errorf("invalid weight: %v", err)
	}

	timeStep, err := time.ParseDuration(elem[2])
	if err != nil {
		return 0, "", 0, fmt.Errorf("invalid duration: %v", err)
	}

	activity := strings.TrimSpace(elem[1])

	return countStep, activity, timeStep, nil
}

func distance(steps int, height float64) float64 {
	// TODO: реализовать функцию

	lenghtStep := height * stepLengthCoefficient

	distanceM := float64(steps) * lenghtStep

	distanceKM := distanceM / mInKm

	return distanceKM
}

func meanSpeed(steps int, height float64, duration time.Duration) float64 {
	// TODO: реализовать функцию

	if duration <= 0 {
		return 0
	}

	distanceKM := distance(steps, height)

	averageSpeed := distanceKM / duration.Hours()

	return averageSpeed
}

func TrainingInfo(data string, weight, height float64) (string, error) {
	// TODO: реализовать функцию

	countStep, typeTraining, timeStep, err := parseTraining(data)
	if err != nil {
		log.Println(err)
		return "", err // ← ВАЖНО: вернуть ошибку, а не только логировать
	}

	switch typeTraining {
	case "Ходьба":
		distanceKm := distance(countStep, height)
		averageSpeed := meanSpeed(countStep, height, timeStep)
		calories, err := WalkingSpentCalories(countStep, weight, height, timeStep)
		if err != nil {
			return "", err
		}
		return fmt.Sprintf("Тип тренировки: %s\nДлительность: %.2f ч.\nДистанция: %.2f км.\nСкорость: %.2f км/ч\nСожгли калорий: %.2f", typeTraining, timeStep.Hours(), distanceKm, averageSpeed, calories), nil
	case "Бег":
		distanceKm := distance(countStep, height)
		averageSpeed := meanSpeed(countStep, height, timeStep)
		calories, err := RunningSpentCalories(countStep, weight, height, timeStep)
		if err != nil {
			return "", err
		}
		return fmt.Sprintf("Тип тренировки: %s\nДлительность: %.2f ч.\nДистанция: %.2f км.\nСкорость: %.2f км/ч\nСожгли калорий: %.2f", typeTraining, timeStep.Hours(), distanceKm, averageSpeed, calories), nil
	default:
		return "", fmt.Errorf("неизвестный тип тренировки")
	}
}

func RunningSpentCalories(steps int, weight, height float64, duration time.Duration) (float64, error) {
	// TODO: реализовать функцию

	if steps <= 0 {
		return 0, fmt.Errorf("invalid steps")
	}

	if weight <= 0 {
		return 0, fmt.Errorf("invalid weight")
	}

	if height <= 0 {
		return 0, fmt.Errorf("invalid height: must be positive")
	}

	if duration <= 0 {
		return 0, fmt.Errorf("invalid duration: must be positive")
	}

	averageSpeed := meanSpeed(steps, height, duration)

	durationMinutes := duration.Minutes()

	calories := (weight * averageSpeed * durationMinutes) / minInH

	return calories, nil
}

func WalkingSpentCalories(steps int, weight, height float64, duration time.Duration) (float64, error) {
	// TODO: реализовать функцию

	if steps <= 0 {
		return 0, fmt.Errorf("invalid steps")
	}

	if weight <= 0 {
		return 0, fmt.Errorf("invalid weight")
	}

	if height <= 0 {
		return 0, fmt.Errorf("invalid height: must be positive")
	}

	if duration <= 0 {
		return 0, fmt.Errorf("invalid duration: must be positive")
	}

	averageSpeed := meanSpeed(steps, height, duration)

	durationMinutes := duration.Minutes()

	calories := (weight * averageSpeed * durationMinutes) / minInH

	caloriesWalking := calories * walkingCaloriesCoefficient

	return caloriesWalking, nil
}
