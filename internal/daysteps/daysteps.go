package daysteps

import (
	"errors"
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
	fields := strings.Split(data, ",")
	if len(fields) != 2 {
		return 0, 0, errors.New("ожидаются количество шагов и длительность прогулки")
	}

	steps, err := strconv.Atoi(fields[0])
	if err != nil {
		return 0, 0, fmt.Errorf("неверное количество шагов: %w", err)
	}
	if steps <= 0 {
		return 0, 0, errors.New("количество шагов должно быть положительным")
	}

	duration, err := time.ParseDuration(fields[1])
	if err != nil {
		return 0, 0, fmt.Errorf("неверная длительность прогулки: %w", err)
	}
	if duration <= 0 {
		return 0, 0, errors.New("длительность прогулки должна быть положительной")
	}

	return steps, duration, nil
}

// DayActionInfo возвращает число шагов, дистанцию и расход калорий за день.
func DayActionInfo(data string, weight, height float64) string {
	steps, duration, err := parsePackage(data)
	if err != nil {
		fmt.Println(err)
		return ""
	}

	km := float64(steps) * stepLength / mInKm
	calories, err := spentcalories.WalkingSpentCalories(steps, weight, height, duration)
	if err != nil {
		fmt.Println(err)
		return ""
	}

	return fmt.Sprintf("Количество шагов: %d.\nДистанция составила %.2f км.\nВы сожгли %.2f ккал.\n",
		steps, km, calories)
}
