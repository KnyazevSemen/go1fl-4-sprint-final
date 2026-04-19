package daysteps

import (
	"errors"
	"strings"
	"time"
)

const (
	// Длина одного шага в метрах
	stepLength = 0.65
	// Количество метров в одном километре
	mInKm = 1000
)

func parsePackage(data string) (int, time.Duration, error) {
	sourceData := strings.Split(data, ",")

	if len(sourceData) != 2 {
		return 0, 0, errors.New("неверный формат данных: ожидается два значения — количество шагов и продолжительность")
	}
}

func DayActionInfo(data string, weight, height float64) string {
	// TODO: реализовать функцию
}
