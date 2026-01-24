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
	//lenStep                    = 0.65 // средняя длина шага.
	mInKm                      = 1000 // количество метров в километре.
	minInH                     = 60   // количество минут в часе.
	stepLengthCoefficient      = 0.45 // коэффициент для расчета длины шага на основе роста.
	walkingCaloriesCoefficient = 0.5  // коэффициент для расчета калорий при ходьбе
)

func parseTraining(data string) (int, string, time.Duration, error) {
	fields := strings.Split(data, ",")
	if len(fields) != 3 {
		return 0, "", 0, errors.New("некорректные данные")
	}
	steps, err := strconv.Atoi(fields[0])
	if err != nil {
		return 0, "", 0, err
	}
	duration, err := time.ParseDuration(fields[2])
	if err != nil {
		return 0, "", 0, err
	}

	vidActive := fields[1]
	if steps <= 0 || duration <= 0 || vidActive == "" {
		return 0, "", 0, errors.New("некорректные данные")
	}
	return steps, vidActive, duration, nil
}

func distance(steps int, height float64) float64 {
	lengthStep := height * stepLengthCoefficient
	return (lengthStep * float64(steps)) / mInKm
}

func meanSpeed(steps int, height float64, duration time.Duration) float64 {
	if duration <= 0 {
		return 0
	}
	distanceInKm := distance(steps, height)
	return distanceInKm / duration.Hours()
}

func TrainingInfo(data string, weight, height float64) (string, error) {
	steps, vidActive, duration, err := parseTraining(data)
	var info = ""
	if err != nil {
		log.Println(err)
		//return "", err
	}
	distance := distance(steps, height)
	speed := meanSpeed(steps, height, duration)
	var calories float64
	switch vidActive {
	case "Ходьба":
		calories, err = WalkingSpentCalories(steps, weight, height, duration)
		if err != nil {
			log.Println(err)
			//return "", err
		}
	case "Бег":
		calories, err = RunningSpentCalories(steps, weight, height, duration)
		if err != nil {
			log.Println(err)
			//return "", err
		}
	default:
		return "", errors.New("неизвестный тип тренировки")
	}
	info = fmt.Sprintf("Тип тренировки: %s\nДлительность: %.2f ч.\n"+
		"Дистанция: %.2f км.\nСкорость: %.2f км/ч\nСожгли калорий: %.2f\n",
		vidActive, duration.Hours(), distance, speed, calories)
	return info, nil
}

func RunningSpentCalories(steps int, weight, height float64, duration time.Duration) (float64, error) {
	if steps <= 0 || duration <= 0 || weight <= 0 || height <= 0 {
		return 0, errors.New("некорректные данные")
	}
	speed := meanSpeed(steps, height, duration)
	calories := (weight * speed * duration.Minutes()) / minInH
	return calories, nil
}

func WalkingSpentCalories(steps int, weight, height float64, duration time.Duration) (float64, error) {
	if steps <= 0 || duration <= 0 || weight <= 0 || height <= 0 {
		return 0, errors.New("некорректные данные")
	}
	speed := meanSpeed(steps, height, duration)
	calories := (weight * speed * duration.Minutes()) / minInH * walkingCaloriesCoefficient
	return calories, nil
}
