package daysteps

import (
	"time"
	"fmt"
	"strings"
	"errors"
	"strconv"
	"log"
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
    parts := strings.Split(data, ",")

    if len(parts) != 2 {
        return 0, 0, errors.New("invalid input format")
    }

    if parts[0] != strings.TrimSpace(parts[0]) ||
       parts[1] != strings.TrimSpace(parts[1]) {
        return 0, 0, errors.New("invalid input format")
    }

    count, err := strconv.Atoi(parts[0])
    if err != nil || count <= 0 {
        return 0, 0, errors.New("invalid steps value")
    }

    duration, err := time.ParseDuration(parts[1])
    if err != nil || duration <= 0 {
        return 0, 0, errors.New("invalid duration value")
    }

    return count, duration, nil
}

	


func DayActionInfo(data string, weight, height float64) string {
	// TODO: реализовать функцию
	count, duration , err := parsePackage(data)
	if err != nil {
		log.Println(err)
		return ""
	}
	meterDistance := float64(count) * stepLength
	kmDistance := meterDistance / mInKm
	calories,err := spentcalories.WalkingSpentCalories(count, weight, height, duration)
	if err != nil {
	log.Println(err)
	return ""
	}
	result := fmt.Sprintf(
    "Количество шагов: %d.\nДистанция составила %.2f км.\nВы сожгли %.2f ккал.\n",
    count,
    kmDistance,
    calories,
)
	return result
}
