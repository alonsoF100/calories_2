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
	Steps        int
	TrainingType string
	Duration     time.Duration
	personaldata.Personal
}

func (t *Training) Parse(datastring string) (err error) {
	chunked := strings.Split(datastring, ",")

	if l := len(chunked); l != 3 {
		return fmt.Errorf("expected slice length: 3, actual slice length: %d", l)
	}

	steps, err := strconv.Atoi(chunked[0])
	if err != nil {
		return fmt.Errorf("failed to get a int from a string = %s: %w", chunked[0], err)
	}
	if steps <= 0 {
		return fmt.Errorf("number of steps must be positive, got: %d", steps)
	}

	duration, err := time.ParseDuration(chunked[2])
	if err != nil {
		return fmt.Errorf("failed to get a time.Duration from a string = %s: %w", chunked[2], err)
	}
	if duration <= 0 {
		return fmt.Errorf("duration must be positive, got: %v", duration)
	}

	t.Steps = steps
	t.TrainingType = chunked[1]
	t.Duration = duration
	return nil
}

func (t Training) ActionInfo() (string, error) {
	distance := spentenergy.Distance(t.Steps, t.Height)

	meanSpeed := spentenergy.MeanSpeed(t.Steps, t.Height, t.Duration)

	var calories float64
	var err error
	switch t.TrainingType {
	case "Бег":
		calories, err = spentenergy.RunningSpentCalories(t.Steps, t.Weight, t.Height, t.Duration)
		if err != nil {
			return "", fmt.Errorf("failed to calculate calories with RunningSpentCalories: %w", err)
		}
	case "Ходьба":
		calories, err = spentenergy.WalkingSpentCalories(t.Steps, t.Weight, t.Height, t.Duration)
		if err != nil {
			return "", fmt.Errorf("failed to calculate calories with WalkingSpentCalories: %w", err)
		}
	default:
		return "", fmt.Errorf("неизвестный тип тренировки: %s", t.TrainingType)
	}

	result := fmt.Sprintf("Тип тренировки: %s\n", t.TrainingType) +
		fmt.Sprintf("Длительность: %.2f ч.\n", t.Duration.Hours()) +
		fmt.Sprintf("Дистанция: %.2f км.\n", distance) +
		fmt.Sprintf("Скорость: %.2f км/ч\n", meanSpeed) +
		fmt.Sprintf("Сожгли калорий: %.2f\n", calories)
	return result, nil
}
