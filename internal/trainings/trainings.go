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
	activity3Parts := strings.Split(datastring, ",")
	if len(activity3Parts) != 3 {
		return fmt.Errorf("ошибка разделения данных на 3 части: количество частей на данный момент: %d", len(activity3Parts))
	}
	stepsPart, err := strconv.Atoi(activity3Parts[0])
	if err != nil {
		return fmt.Errorf("ошибка в данных о количестве шагов %w", err)
	}
	if stepsPart <= 0 {
		return fmt.Errorf("количество шагов должно быть больше нуля")
	}
	t.Steps = stepsPart

	if activity3Parts[1] == "" {
		return fmt.Errorf("пустая строка типа тренировки")
	}
	t.TrainingType = activity3Parts[1]

	timePart, err := time.ParseDuration(activity3Parts[2])
	if err != nil {
		return fmt.Errorf("ошибка разбора времени: %w", err)
	}
	if timePart <= 0 {
		return fmt.Errorf("количество времени должно быть больше нуля")
	}
	t.Duration = timePart

	return nil
}

func (t Training) ActionInfo() (string, error) {
	distanceTotal := spentenergy.Distance(t.Steps, t.Personal.Height)
	meanSpeedTotal := spentenergy.MeanSpeed(t.Steps, t.Personal.Height, t.Duration)

	var calcCalories float64
	var err error
	switch t.TrainingType {
	case "Ходьба":
		calcCalories, err = spentenergy.WalkingSpentCalories(t.Steps, t.Personal.Weight, t.Personal.Height, t.Duration)
		if err != nil {
			return "", fmt.Errorf("ошибка расчёта калорий при ходьбе %w", err)
		}
	case "Бег":
		calcCalories, err = spentenergy.RunningSpentCalories(t.Steps, t.Personal.Weight, t.Personal.Height, t.Duration)
		if err != nil {
			return "", fmt.Errorf("ошибка расчёта калорий при беге %w", err)
		}
	default:
		return "", fmt.Errorf("неизвестный тип тренировки, текущий тип %s", t.TrainingType)
	}

	return fmt.Sprintf("Тип тренировки: %s\nДлительность: %.2f ч.\nДистанция: %.2f км.\nСкорость: %.2f км/ч\nСожгли калорий: %.2f\n",
		t.TrainingType, t.Duration.Hours(), distanceTotal, meanSpeedTotal, calcCalories), nil
}
