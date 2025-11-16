package spentenergy

import (
	"errors"
	"log"
	"time"
)

// Основные константы, необходимые для расчетов.
const (
	mInKm                      = 1000 // количество метров в километре.
	minInH                     = 60   // количество минут в часе.
	stepLengthCoefficient      = 0.45 // коэффициент для расчета длины шага на основе роста.
	walkingCaloriesCoefficient = 0.5  // коэффициент для расчета калорий при ходьбе.
)

func WalkingSpentCalories(steps int, weight, height float64, duration time.Duration) (float64, error) {

	calories, err := RunningSpentCalories(steps, weight, height, duration)
	if err != nil {
		log.Println(err)
		return 0, err
	}

	return calories * walkingCaloriesCoefficient, nil
}

func RunningSpentCalories(steps int, weight, height float64, duration time.Duration) (float64, error) {

	var err error

	if steps <= 0 {
		err = errors.New("steps must be > 0")
		log.Println(err)
		return 0, err
	}

	if weight <= 0 {
		err = errors.New("weight must be > 0")
		log.Println(err)
		return 0, err
	}

	if height <= 0 {
		err = errors.New("height must be > 0")
		log.Println(err)
		return 0, err
	}

	if duration.Minutes() <= 0 {
		err = errors.New("time your trainig equal zero")
		log.Println(err)
		return 0, err
	}

	speed := MeanSpeed(steps, height, duration)

	calories := (speed * duration.Minutes() * weight) / minInH

	return calories, nil
}

func MeanSpeed(steps int, height float64, duration time.Duration) float64 {

	if duration.Minutes() <= 0 {
		return 0
	}

	dist := Distance(steps, height)
	speed := dist / duration.Hours()

	return speed
}

func Distance(steps int, height float64) float64 {

	stepLength := height * stepLengthCoefficient
	distanceInKm := stepLength * float64(steps) / mInKm

	return distanceInKm
}
