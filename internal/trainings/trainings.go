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
	s := strings.Split(datastring, ",")

	if len(s) != 3 {
		return fmt.Errorf("invalid datastring value")
	}

	steps, err := strconv.Atoi(s[0])
	if err != nil {
		return fmt.Errorf("invalid steps value: %w", err)
	}
	if steps <= 0 {
		return fmt.Errorf("invalid steps %d", steps)
	}
	t.Steps = steps

	t.TrainingType = s[1]

	timeWalking, err := time.ParseDuration(s[2])
	if err != nil {
		return fmt.Errorf("invalid duration value: %w", err)
	}
	if timeWalking <= 0 {
		return fmt.Errorf("invalid duration %v", timeWalking)
	}
	t.Duration = timeWalking

	return nil

}

func (t Training) ActionInfo() (string, error) {
	// TODO: реализовать функцию
	var typeTraining string
	switch t.TrainingType {
	case "Бег":
		typeTraining = "Бег"
	case "Ходьба":
		typeTraining = "Ходьба"
	default:
		return "", fmt.Errorf("неизвестный тип тренировки")
	}

	lasting := t.Duration
	dist := spentenergy.Distance(t.Steps, t.Personal.Height)
	speed := spentenergy.MeanSpeed(t.Steps, t.Personal.Height, t.Duration)
	var calories float64

	switch typeTraining {
	case "Ходьба":
		value, err := spentenergy.WalkingSpentCalories(t.Steps, float64(t.Personal.Weight), t.Personal.Height, t.Duration)
		if err != nil {
			return "", fmt.Errorf("failed to calculate walking calories: %w", err)
		}
		calories = value
	case "Бег":
		value, err := spentenergy.RunningSpentCalories(t.Steps, float64(t.Personal.Weight), t.Personal.Height, t.Duration)
		if err != nil {
			return "", fmt.Errorf("failed to calculate running calories: %w", err)
		}
		calories = value

	}

	result := fmt.Sprintf("Тип тренировки: %s\nДлительность: %.2f ч.\nДистанция: %.2f км.\nСкорость: %.2f км/ч\nСожгли калорий: %.2f\n", typeTraining, lasting.Hours(), dist, speed, calories)

	return result, nil
}
