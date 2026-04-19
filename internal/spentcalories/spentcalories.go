package spentcalories

import (
	"errors"
	"fmt"
	"log"
	"strconv"
	"strings"
	"time"
)

// Основные константы, необходимые для расчетов.
const (
	mInKm                      = 1000 // количество метров в километре.
	minInH                     = 60   // количество минут в часе.
	stepLengthCoefficient      = 0.45 // коэффициент для расчета длины шага на основе роста.
	walkingCaloriesCoefficient = 0.5  // коэффициент для расчета калорий при ходьбе
)

func parseTraining(data string) (int, string, time.Duration, error) {
	dataInParts := strings.Split(data, ",")

	if len(dataInParts) != 3 {
		return 0, "", 0, errors.New("неверный формат данных: ожидается 3 значения — количество шагов, вид и продолжительность активности")
	}

	steps, err := strconv.Atoi(dataInParts[0])
	if err != nil {
		return 0, "", 0, fmt.Errorf("некорректное количество шагов: %w", err)
	}

	if steps <= 0 {
		return 0, "", 0, errors.New("количество шагов должно быть больше 0")
	}

	activity := dataInParts[1]

	duration, err := time.ParseDuration(dataInParts[2])
	if err != nil {
		return 0, "", 0, fmt.Errorf("неверная продолжительность: %w", err)
	}

	if duration <= 0 {
		return 0, "", 0, errors.New("продолжительность должна быть больше 0")
	}

	return steps, activity, duration, nil
}

func distance(steps int, height float64) float64 {
	lengthOfStep := height * stepLengthCoefficient

	totalDistanceMeters := float64(steps) * lengthOfStep

	distOfKm := totalDistanceMeters / mInKm

	return distOfKm
}

func meanSpeed(steps int, height float64, duration time.Duration) float64 {
	if duration <= 0 {
		return 0
	}

	distOfKm := distance(steps, height)

	durationOfHours := duration.Hours()

	speed := distOfKm / durationOfHours

	return speed
}

func RunningSpentCalories(steps int, weight, height float64, duration time.Duration) (float64, error) {
	if steps <= 0 {
		return 0, errors.New("количество шагов должно быть больше 0")
	}
	if weight <= 0 {
		return 0, errors.New("вес должен быть больше 0")
	}
	if height <= 0 {
		return 0, errors.New("рост должен быть больше 0")
	}
	if duration <= 0 {
		return 0, errors.New("продолжительность должна быть больше 0")
	}

	meanSpeed := meanSpeed(steps, height, duration)

	if meanSpeed == 0 {
		return 0, errors.New("не удалось рассчитать скорость")
	}

	durationInMinutes := duration.Minutes()

	if durationInMinutes <= 0 {
		return 0, errors.New("продолжительность в минутах должна быть больше 0")
	}

	calories := (weight * meanSpeed * durationInMinutes) / minInH

	return calories, nil
}

func WalkingSpentCalories(steps int, weight, height float64, duration time.Duration) (float64, error) {
	if steps <= 0 {
		return 0, errors.New("количество шагов должно быть больше 0")
	}
	if weight <= 0 {
		return 0, errors.New("вес должен быть больше 0")
	}
	if height <= 0 {
		return 0, errors.New("рост должен быть больше 0")
	}
	if duration <= 0 {
		return 0, errors.New("продолжительность должна быть больше 0")
	}

	meanSpeed := meanSpeed(steps, height, duration)

	if meanSpeed == 0 {
		return 0, errors.New("не удалось рассчитать скорость")
	}

	durationInMinutes := duration.Minutes()

	if durationInMinutes <= 0 {
		return 0, errors.New("продолжительность в минутах должна быть больше 0")
	}

	tempCalories := (weight * meanSpeed * durationInMinutes) / minInH

	calories := tempCalories * walkingCaloriesCoefficient

	return calories, nil
}

func TrainingInfo(data string, weight, height float64) (string, error) {
	var calories float64
	var errorCalories error

	steps, activity, duration, err := parseTraining(data)
	if err != nil {
		log.Println(err)
		return "", err
	}

	distanceOfKm := distance(steps, height)
	speed := meanSpeed(steps, height, duration)

	switch activity {

	case "Ходьба":
		calories, errorCalories = WalkingSpentCalories(steps, weight, height, duration)

	case "Бег":
		calories, errorCalories = RunningSpentCalories(steps, weight, height, duration)

	default:
		errorUnknown := errors.New("неизвестный тип тренировки: " + activity)
		log.Println(errorUnknown)
		return "", errorUnknown
	}

	if errorCalories != nil {
		log.Println("ошибка при расчёте калорий:", errorCalories)
		return "", errorCalories
	}

	durationHours := duration.Hours()

	result := fmt.Sprintf(
		"Тип тренировки: %s\nДлительность: %.2f ч.\nДистанция: %.2f км.\nСкорость: %.2f км/ч\nСожгли калорий: %.2f\n",
		activity, durationHours, distanceOfKm, speed, calories,
	)

	return result, nil
}
