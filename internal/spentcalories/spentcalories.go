package spentcalories

import (
	"strings"
	"time"
	"errors"
	"strconv"
	"log"
	"fmt"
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

	parts:= strings.Split(strings.TrimSpace(data), ",")
	if len(parts) != 3 {
	return 0,"",0,errors.New("invalid input format")
}
	stepsStr := strings.TrimSpace(parts[0])
	activity := strings.TrimSpace(parts[1])
	durationStr := strings.TrimSpace(parts[2])
	if stepsStr == "" || activity == "" || durationStr == "" {
	return 0, "", 0, errors.New("invalid input format")
}
	count,err:= strconv.Atoi(stepsStr)
	if err != nil || count <= 0{
	return 0,"",0,errors.New("invalid steps value")
}
	duration, err := time.ParseDuration(durationStr)
	if err != nil || duration <= 0 {
	return 0,"",0,errors.New("invalid duration value")
}
	return count,activity,duration,nil
}

func distance(steps int, height float64) float64 {
	// TODO: реализовать функцию
	if steps <= 0 || height <= 0 {
	return 0
	}
	strideLength:= height * stepLengthCoefficient
	passedSteps:= float64(steps) * strideLength
	allDistance:= passedSteps / mInKm
	return allDistance
}

func meanSpeed(steps int, height float64, duration time.Duration) float64 {
	// TODO: реализовать функцию
	if steps <= 0 || height <= 0 || duration <= 0 {
	return 0
}
	allDistance:= distance(steps,height)
	hours := duration.Hours()
	if hours <= 0 {
	return 0
}
	averageSpeed:= allDistance / hours
	return averageSpeed
}

func TrainingInfo(data string, weight, height float64) (string, error) {
	// TODO: реализовать функцию
	steps,activity,duration,err:= parseTraining(data)
if err != nil {
    log.Println(err)
    return "", err
}

var calories float64

switch activity {
case "Ходьба":
    calories, err = WalkingSpentCalories(steps, weight, height, duration)
case "Бег":
    calories, err = RunningSpentCalories(steps, weight, height, duration)
 default:
    return "", fmt.Errorf("неизвестный тип тренировки")
}

if err != nil {
    log.Println(err)
    return "", err
 }

 dist := distance(steps, height)
 speed := meanSpeed(steps, height, duration)

return fmt.Sprintf(
    "Тип тренировки: %s\nДлительность: %.2f ч.\nДистанция: %.2f км.\nСкорость: %.2f км/ч\nСожгли калорий: %.2f\n",
    activity,
    duration.Hours(),
    dist,
    speed,
    calories,
 ), nil
}

func RunningSpentCalories(steps int, weight, height float64, duration time.Duration) (float64, error) {
	// TODO: реализовать функцию
	if steps <= 0 || weight <= 0 || height <= 0 || duration <= 0 {
		return 0,errors.New("invalid input parameters")
	}
	averageSpeed:= meanSpeed(steps,height,duration)
	calories:= (weight * averageSpeed * duration.Minutes()) / minInH
	return calories,nil 
}

func WalkingSpentCalories(steps int, weight, height float64, duration time.Duration) (float64, error) {
	// TODO: реализовать функцию
	if steps <= 0 || weight <= 0 || height <= 0 || duration <= 0 {
		return 0,errors.New("invalid input parameters")
	}
	averageSpeed:= meanSpeed(steps,height,duration)
	if averageSpeed <=0 {
		return 0,errors.New("invalid speed")
	}
	calories:= ((weight * averageSpeed * duration.Minutes()) / minInH) *  walkingCaloriesCoefficient
	return calories, nil 
}
