package daysteps

import (
	"errors"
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
	dataInParts := strings.Split(data, ",")

	if len(dataInParts) != 2 {
		return 0, 0, errors.New("неверный формат: ожидается 2 значения — количество шагов и продолжительность")
	}

	steps, err := strconv.Atoi(dataInParts[0])
	if err != nil {
		return 0, 0, fmt.Errorf("некорректное количество шагов: %w", err)
	}

	if steps <= 0 {
		return 0, 0, errors.New("количество шагов должно быть больше 0")
	}

	duration, err := time.ParseDuration(dataInParts[1])
	if err != nil {
		return 0, 0, fmt.Errorf("неверная продолжительность: %w", err)
	}

	if duration <= 0 {
		log.Println("ошибка: продолжительность должна быть больше 0, получена:", duration)
		return 0, 0, errors.New("продолжительность должна быть больше 0")
	}

	return steps, duration, nil

}

func DayActionInfo(data string, weight, height float64) string {
	steps, duration, err := parsePackage(data)
	if err != nil {
		fmt.Println("ошибка от parsePackage:", err)
		log.Println(err)
		return ""
	}

	if steps <= 0 {
		return ""
	}

	distOfMeters := float64(steps) * stepLength
	distOfKm := distOfMeters / mInKm

	calories, err := spentcalories.WalkingSpentCalories(steps, weight, height, duration)
	if err != nil {
		fmt.Println("ошибка от WalkingSpentCalories:", err)
		return ""
	}

	result := fmt.Sprintf(
		"Количество шагов: %d.\nДистанция составила %.2f км.\nВы сожгли %.2f ккал.\n",
		steps, distOfKm, calories,
	)

	return result

}
