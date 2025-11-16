package trainings

import (
	"errors"
	"fmt"
	"log"
	"strconv"
	"strings"
	"time"

	"github.com/Yandex-Practicum/tracker/internal/personaldata"
	"github.com/Yandex-Practicum/tracker/internal/spentenergy"
)

type Training struct {
	Steps        int
	TrainingType string
	Duration     time.Duration
	personaldata.Personal
}

func (t *Training) Parse(datastring string) (err error) {

	data := strings.Split(datastring, ",")

	if len(data) != 3 {
		err = errors.New("it is not possible to convert a string to an int")
		log.Println(err)
		return err
	}

	t.Steps, err = strconv.Atoi(data[0])
	if err != nil {
		log.Println(err)
		return err
	}

	if t.Steps <= 0 {
		err = errors.New("count steps must be > 0")
		log.Println(err)
		return err
	}

	t.TrainingType = data[1]

	t.Duration, err = time.ParseDuration(data[2])
	if err != nil {
		log.Println(err)
		return err
	}

	if t.Duration.Minutes() <= 0 {
		err = errors.New("duration must be > 0")
		log.Println(err)
		return err
	}

	return err
}

func (t Training) ActionInfo() (string, error) {

	var calories float64
	var err error

	dist := spentenergy.Distance(t.Steps, t.Personal.Height)
	speed := spentenergy.MeanSpeed(t.Steps, t.Personal.Height, t.Duration)

	switch t.TrainingType {
	case "Бег":
		calories, err = spentenergy.RunningSpentCalories(t.Steps, t.Personal.Weight, t.Personal.Height, t.Duration)
	case "Ходьба":
		calories, err = spentenergy.WalkingSpentCalories(t.Steps, t.Personal.Weight, t.Personal.Height, t.Duration)
	default:
		err = errors.New("неизвестный тип тренировки")
		log.Println(err)
		return "", err
	}

	result := fmt.Sprintf("Тип тренировки: %s\nДлительность: %.2f ч.\nДистанция: %.2f км.\nСкорость: %.2f км/ч\nСожгли калорий: %.2f\n",
		t.TrainingType, t.Duration.Hours(), dist, speed, calories)

	return result, err

}
