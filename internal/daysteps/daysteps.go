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
	s := strings.Split(datastring, ",")
	if len(s) != 2 {
		return fmt.Errorf("invalid datastring value")
	}

	steps, err := strconv.Atoi(s[0])
	if err != nil {
		return fmt.Errorf("invalid steps value: %w", err)
	}
	if steps <= 0 {
		return fmt.Errorf("invalid steps value: %v", steps)
	}
	ds.Steps = steps

	duration, err := time.ParseDuration(s[1])
	if err != nil {
		return fmt.Errorf("invalid duration value: %w", err)
	}
	if duration <= 0 {
		return fmt.Errorf("invalid duration value: %v", duration)
	}

	ds.Duration = duration
	return nil
}

func (ds DaySteps) ActionInfo() (string, error) {
	// TODO: реализовать функцию

	dist := spentenergy.Distance(ds.Steps, ds.Height)
	calories, err := spentenergy.WalkingSpentCalories(ds.Steps, float64(ds.Personal.Weight), ds.Personal.Height, ds.Duration)
	if err != nil {
		return "", fmt.Errorf("failed to calculate walking calories: %w", err)
	}

	result := fmt.Sprintf("Количество шагов: %d.\nДистанция составила %.2f км.\nВы сожгли %.2f ккал.\n", ds.Steps, dist, calories)

	return result, nil
}
