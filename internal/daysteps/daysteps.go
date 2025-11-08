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
	Steps    int
	Duration time.Duration
	personaldata.Personal
}

func (ds *DaySteps) Parse(datastring string) (err error) {
	chunked := strings.Split(datastring, ",")
	if l := len(chunked); l != 2 {
		return fmt.Errorf("expected slice length: 2, actual slice length: %d", l)
	}

	steps, err := strconv.Atoi(chunked[0])
	if err != nil {
		return fmt.Errorf("failed to get a int from a string = %s: %w", chunked[0], err)
	}
	if steps <= 0 {
		return fmt.Errorf("number of steps must be positive, got: %d", steps)
	}

	duration, err := time.ParseDuration(chunked[1])
	if err != nil {
		return fmt.Errorf("failed to get a time.Duration from a string = %s: %w", chunked[1], err)
	}
	if duration <= 0 {
		return fmt.Errorf("duration must be positive, got: %v", duration)
	}

	ds.Steps = steps
	ds.Duration = duration
	return nil
}

func (ds DaySteps) ActionInfo() (string, error) {
	distance := spentenergy.Distance(ds.Steps, ds.Height)

	calories, err := spentenergy.WalkingSpentCalories(ds.Steps, ds.Weight, ds.Height, ds.Duration)
	if err != nil {
		return "", fmt.Errorf("failed to calculate calories with WalkingSpentCalories: %w", err)
	}

	result := fmt.Sprintf("Количество шагов: %d.\n", ds.Steps) +
		fmt.Sprintf("Дистанция составила %.2f км.\n", distance) +
		fmt.Sprintf("Вы сожгли %.2f ккал.\n", calories)
	return result, nil
}
