package daysteps

import (
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/Yandex-Practicum/tracker/internal/personaldata"
	"github.com/Yandex-Practicum/tracker/internal/spentenergy"
)

type DaySteps struct {
	Steps                 int           //количество шагов.
	Duration              time.Duration //длительность прогулки.
	personaldata.Personal               //встроенная структура Personal из пакета personaldata, у которой есть метод Print().
}

func (ds *DaySteps) Parse(datastring string) (err error) {
	parts := strings.Split(datastring, ",")

	if len(parts) != 2 {
		return fmt.Errorf("incorrect data string format")
	}

	steps, err := strconv.Atoi(parts[0])
	if err != nil {
		return err
	}

	if steps <= 0 {
		return fmt.Errorf("number of steps cannot be less than or equal to zero")
	}
	ds.Steps = steps

	duration, err := time.ParseDuration(parts[1])
	if err != nil {
		return err
	}

	if duration <= 0 {
		return fmt.Errorf("duration cannot be less than or equal to zero")
	}
	ds.Duration = duration

	return nil
}

func (ds DaySteps) ActionInfo() (string, error) {
	distance := spentenergy.Distance(ds.Steps, ds.Height)

	calories, err := spentenergy.WalkingSpentCalories(ds.Steps, ds.Weight, ds.Height, ds.Duration)
	if err != nil {
		return "", err
	}

	result := fmt.Sprintf("Количество шагов: %d.\n"+
		"Дистанция составила %.2f км.\n"+
		"Вы сожгли %.2f ккал.\n",
		ds.Steps,
		distance,
		calories)

	return result, nil
}
