package trainings

import (
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/Yandex-Practicum/tracker/internal/personaldata"
	"github.com/Yandex-Practicum/tracker/internal/spentenergy"
)

type Training struct {
	Steps                 int           //количество шагов, проделанных за тренировку.
	TrainingType          string        //тип тренировки(бег или ходьба).
	Duration              time.Duration //длительность тренировки.
	personaldata.Personal               //встроенная структура Personal из пакета personaldata, у которой есть метод Print().
}

func (t *Training) Parse(datastring string) (err error) {
	parts := strings.Split(datastring, ",")

	if len(parts) != 3 {
		return fmt.Errorf("incorrect data string format")
	}

	steps, err := strconv.Atoi(parts[0])
	if err != nil {
		return err
	}

	if steps <= 0 {
		return fmt.Errorf("number of steps cannot be less than or equal to zero")
	}
	t.Steps = steps

	t.TrainingType = parts[1]

	duration, err := time.ParseDuration(parts[2])
	if err != nil {
		return err
	}

	if duration <= 0 {
		return fmt.Errorf("duration cannot be less than or equal to zero")
	}

	t.Duration = duration

	return nil
}

func (t Training) ActionInfo() (string, error) {
	distance := spentenergy.Distance(t.Steps, t.Height)
	meanSpeed := spentenergy.MeanSpeed(t.Steps, t.Height, t.Duration)
	var calories float64
	var err error

	if t.TrainingType == "Бег" {
		calories, err = spentenergy.RunningSpentCalories(t.Steps, t.Weight, t.Height, t.Duration)
		if err != nil {
			return "", err // Возвращаем ошибку, если она произошла
		}
	} else if t.TrainingType == "Ходьба" {
		// Рассчитываем калории для ходьбы или другой тип тренировки
		calories, err = spentenergy.WalkingSpentCalories(t.Steps, t.Weight, t.Height, t.Duration)
		if err != nil {
			return "", err // Возвращаем ошибку, если она произошла
		}
	} else {
		return "", fmt.Errorf("unknown type of training")
	}

	result := fmt.Sprintf("Тип тренировки: %s\n"+
		"Длительность: %.2f ч.\n"+
		"Дистанция: %.2f км.\n"+
		"Скорость: %.2f км/ч\n"+
		"Сожгли калорий: %.2f\n",
		t.TrainingType,
		t.Duration.Hours(),
		distance,
		meanSpeed,
		calories)

	return result, nil
}
