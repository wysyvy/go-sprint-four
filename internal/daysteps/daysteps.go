package daysteps

import (
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/Yandex-Practicum/tracker/internal/spentcalories"
)

const (
	// Длина одного шага в метрах
	stepLength = 0.65
	// Количество метров в одном километре
	mInKm = 1000
)

func parsePackage(data string) (int, time.Duration, error) {
	// TODO: реализовать функцию

	if data == "" {
		return 0, 0, fmt.Errorf("invalid format")
	}

	elem := strings.Split(data, ",")
	if len(elem) != 2 {
		return 0, 0, fmt.Errorf("invalid format")
	}

	stepsStr := strings.TrimSpace(elem[0])
	durationStr := strings.TrimSpace(elem[1])

	countStep, err := strconv.Atoi(stepsStr)
	if err != nil {
		return 0, 0, fmt.Errorf("invalid steps: %v", err)
	}

	if countStep <= 0 {
		return 0, 0, fmt.Errorf("invalid format")
	}

	timeStep, err := time.ParseDuration(durationStr)
	if err != nil {
		return 0, 0, fmt.Errorf("invalid duration: %v", err)
	}

	if timeStep <= 0 {
		return 0, 0, fmt.Errorf("invalid duration")
	}

	return countStep, timeStep, nil
}

func DayActionInfo(data string, weight, height float64) string {
	// TODO: реализовать функцию

	countStep, timeStep, err := parsePackage(data)
	if err != nil {
		fmt.Println("invalid:", err)
		return ""
	}

	if countStep <= 0 {
		return ""
	}

	distanceM := float64(countStep) * stepLength
	distanceKM := float64(distanceM) / mInKm

	countCalories, err := spentcalories.WalkingSpentCalories(countStep, weight, height, timeStep)
	if err != nil {
		fmt.Println("invalid:", err)
		return ""
	}

	return fmt.Sprintf("Количество шагов: %d.\nДистанция составила %.2f км.\nВы сожгли %.2f ккал.\n", countStep, distanceKM, countCalories)
}
