package spentcalories

import (
	"errors"
	"fmt"
	"log"
	"math"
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
	fields := strings.Split(data, ",")
	if len(fields) != 3 {
		return 0, "", 0, errors.New("ожидаются шаги, тип тренировки и длительность")
	}

	steps, err := strconv.Atoi(fields[0])
	if err != nil {
		return 0, "", 0, fmt.Errorf("неверное количество шагов: %w", err)
	}
	if steps <= 0 {
		return 0, "", 0, errors.New("количество шагов должно быть положительным")
	}

	duration, err := time.ParseDuration(fields[2])
	if err != nil {
		return 0, "", 0, fmt.Errorf("неверная длительность тренировки: %w", err)
	}
	if duration <= 0 {
		return 0, "", 0, errors.New("длительность тренировки должна быть положительной")
	}

	return steps, fields[1], duration, nil
}

func distance(steps int, height float64) float64 {
	stepLength := height * stepLengthCoefficient
	return float64(steps) * stepLength / mInKm
}

func meanSpeed(steps int, height float64, duration time.Duration) float64 {
	if duration <= 0 {
		return 0
	}
	return distance(steps, height) / duration.Hours()
}

// TrainingInfo возвращает отчёт о пробежке или ходьбе.
func TrainingInfo(data string, weight, height float64) (string, error) {
	steps, activity, duration, err := parseTraining(data)
	if err != nil {
		log.Println(err)
		return "", err
	}

	var calories float64
	switch activity {
	case "Бег":
		calories, err = RunningSpentCalories(steps, weight, height, duration)
	case "Ходьба":
		calories, err = WalkingSpentCalories(steps, weight, height, duration)
	default:
		return "", errors.New("неизвестный тип тренировки")
	}
	if err != nil {
		return "", err
	}

	km := distance(steps, height)
	speed := meanSpeed(steps, height, duration)
	return fmt.Sprintf("Тип тренировки: %s\nДлительность: %.2f ч.\nДистанция: %.2f км.\n"+
		"Скорость: %.2f км/ч\nСожгли калорий: %.2f\n",
		activity, duration.Hours(), km, speed, calories), nil
}

// RunningSpentCalories рассчитывает расход калорий при беге.
func RunningSpentCalories(steps int, weight, height float64, duration time.Duration) (float64, error) {
	if steps <= 0 || duration <= 0 {
		return 0, errors.New("количество шагов и длительность должны быть положительными")
	}
	if weight <= 0 || math.IsNaN(weight) || math.IsInf(weight, 0) {
		return 0, errors.New("некорректный вес")
	}
	if height <= 0 || math.IsNaN(height) || math.IsInf(height, 0) {
		return 0, errors.New("некорректный рост")
	}

	speed := meanSpeed(steps, height, duration)
	return weight * speed * duration.Minutes() / minInH, nil
}

// WalkingSpentCalories применяет коэффициент ходьбы к базовому расходу калорий.
func WalkingSpentCalories(steps int, weight, height float64, duration time.Duration) (float64, error) {
	calories, err := RunningSpentCalories(steps, weight, height, duration)
	if err != nil {
		return 0, err
	}
	return calories * walkingCaloriesCoefficient, nil
}
