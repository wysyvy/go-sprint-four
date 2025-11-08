package daysteps

import (
	"fmt"
	"log"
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

	stepsStr := elem[0]
	durationStr := elem[1]

	if strings.HasPrefix(stepsStr, " ") || strings.HasSuffix(stepsStr, " ") ||
		strings.HasPrefix(durationStr, " ") || strings.HasSuffix(durationStr, " ") {
		return 0, 0, fmt.Errorf("invalid format")
	}

	countStep, err := strconv.Atoi(stepsStr)
	if err != nil {
		return 0, 0, fmt.Errorf("invalid format")
	}

	if countStep <= 0 {
		return 0, 0, fmt.Errorf("invalid format")
	}

	timeStep, err := time.ParseDuration(durationStr)
	if err != nil {
		return 0, 0, fmt.Errorf("invalid format")
	}

	if timeStep <= 0 {
		return 0, 0, fmt.Errorf("invalid format")
	}

	return countStep, timeStep, nil

}

func DayActionInfo(data string, weight, height float64) string {
	// TODO: реализовать функцию

	countStep, timeStep, err := parsePackage(data)
	if err != nil {
		log.Println("invalid:", err)
		return ""
	}

	if countStep <= 0 {
		return ""
	}

	distanceM := float64(countStep) * stepLength
	distanceKM := float64(distanceM) / mInKm

	countCalories, err := spentcalories.WalkingSpentCalories(countStep, weight, height, timeStep)
	if err != nil {
		log.Println("invalid:", err)
		return ""
	}

	return fmt.Sprintf("Количество шагов: %d.\nДистанция составила %.2f км.\nВы сожгли %.2f ккал.\n", countStep, distanceKM, countCalories)
}
