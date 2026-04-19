package daysteps

import (
	"fmt"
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
	parts := strings.SplitN(text, ":", 2)
	fmt.Println(parts) // [часть1 часть2:часть3:часть4]
}

func DayActionInfo(data string, weight, height float64) string {
	// TODO: реализовать функцию
}
