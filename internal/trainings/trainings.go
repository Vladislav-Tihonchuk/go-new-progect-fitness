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
	// TODO: добавить поля
	Steps        int
	TrainingType string
	Duration     time.Duration
	personaldata.Personal
}

func (t *Training) Parse(datastring string) (err error) {
	// TODO: реализовать функцию
	separation := strings.Split(datastring, ",")
	if len(separation) != 3 {
		return fmt.Errorf("длина строки больше 3")
	}
	step, err := strconv.Atoi(separation[0])
	if err != nil {
		return fmt.Errorf("ошибка преобразования шагов: %w", err)
	}
	if step <= 0 {
		return fmt.Errorf("количество имеет отрицательное значение")
	}
	t.Steps = step
	t.TrainingType = separation[1]
	duration, err := time.ParseDuration(separation[2])
	if err != nil {
		return fmt.Errorf("ошибка преобразования времени: %w", err)
	}
	if duration <= 0 {
		return fmt.Errorf("длительность имеет отрицательное значение")
	}
	t.Duration = duration
	return nil

}

func (t Training) ActionInfo() (string, error) {
	// TODO: реализовать функцию
	dist := spentenergy.Distance(t.Steps, t.Height)
	averageSpeed := spentenergy.MeanSpeed(t.Steps, t.Height, t.Duration)
	var calories float64
	var err error
	if t.TrainingType == "Бег" {
		calories, err = spentenergy.RunningSpentCalories(t.Steps, t.Weight, t.Height, t.Duration)
		if err != nil {
			return "", err
		}
	} else if t.TrainingType == "Ходьба" {
		calories, err = spentenergy.WalkingSpentCalories(t.Steps, t.Weight, t.Height, t.Duration)
		if err != nil {
			return "", err
		}
	} else {
		return "", fmt.Errorf("неизвестный тип тренировки")
	}
	infoTraining := fmt.Sprintf("Тип тренировки: %s\nДлительность: %.2f ч.\nДистанция: %.2f км.\nСкорость: %.2f км/ч\nСожгли калорий: %.2f\n",
		t.TrainingType, t.Duration.Hours(), dist, averageSpeed, calories)
	return infoTraining, nil
}
