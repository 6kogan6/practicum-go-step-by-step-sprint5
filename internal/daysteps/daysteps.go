package daysteps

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

type DaySteps struct {
	Steps    int
	Duration time.Duration
	personaldata.Personal
}

func (ds *DaySteps) Parse(datastring string) (err error) {

	data := strings.Split(datastring, ",")

	if len(data) != 2 {
		err = errors.New("length data must be = 2")
		log.Println(err)
		return err
	}

	ds.Steps, err = strconv.Atoi(data[0])
	if err != nil {
		log.Println(err)
		return err
	}

	if ds.Steps <= 0 {
		err = errors.New("count steps must be > 0")
		log.Println(err)
		return err
	}

	ds.Duration, err = time.ParseDuration(data[1])
	if err != nil {
		log.Println(err)
		return err
	}

	if ds.Duration.Minutes() <= 0 {
		err = errors.New("duration must be > 0")
		log.Println(err)
		return err
	}

	return err
}

func (ds DaySteps) ActionInfo() (string, error) {

	var err error
	var calories float64

	dist := spentenergy.Distance(ds.Steps, ds.Personal.Height)

	calories, err = spentenergy.WalkingSpentCalories(ds.Steps, ds.Personal.Weight, ds.Personal.Height, ds.Duration)
	if err != nil {
		log.Println(err)
		return "", err
	}

	result := fmt.Sprintf("Количество шагов: %d.\nДистанция составила %.2f км.\nВы сожгли %.2f ккал.\n", ds.Steps, dist, calories)

	return result, err
}
