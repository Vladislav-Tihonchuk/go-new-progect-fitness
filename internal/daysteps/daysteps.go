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
	// TODO: добавить поля
	Steps    int
	Duration time.Duration
	personaldata.Personal
}

func (ds *DaySteps) Parse(datastring string) (err error) {
	// TODO: реализовать функцию
	separation := strings.Split(datastring, ",")
	if len(separation) != 2 {
		return fmt.Errorf("длина строки больше 2")
	}
	step, err := strconv.Atoi(separation[0])
	if err != nil {
		return fmt.Errorf("ошибка преобразования шагов:%w", err)
	}
	if step <= 0 {
		return fmt.Errorf("количество шагов имеет отрицательное значение")
	}
	ds.Steps = step
	duration, err := time.ParseDuration(separation[1])
	if err != nil {
		return fmt.Errorf("ошибка преобразования продолжительности:%w", err)
	}
	if duration <= 0 {
		return fmt.Errorf("длительность имеет отрицательное значение")
	}
	ds.Duration = duration
	return nil
}

func (ds DaySteps) ActionInfo() (string, error) {
	// TODO: реализовать функцию
	dist := spentenergy.Distance(ds.Steps, ds.Height)
	calories, err := spentenergy.WalkingSpentCalories(ds.Steps, ds.Weight, ds.Height, ds.Duration)
	if err != nil {
		return "", fmt.Errorf("ошибка подсчёта сожённых калорий:%w", err)
	}
	info := fmt.Sprintf("Количество шагов: %d.\nДистанция составила %.2f км.\nВы сожгли %.2f ккал.\n", ds.Steps, dist, calories)
	return info, nil
}
