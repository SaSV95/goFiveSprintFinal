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
	activity2Parts := strings.Split(datastring, ",")
	if len(activity2Parts) != 2 {
		return fmt.Errorf("ошибка разделения данных на 2 части: количество частей на данный момент: %d", len(activity2Parts))
	}
	stepsPart, err := strconv.Atoi(activity2Parts[0])
	if err != nil {
		return fmt.Errorf("ошибка в данных о количестве шагов %v", err)
	}
	if stepsPart <= 0 {
		return fmt.Errorf("количество шагов должно быть больше нуля")
	}
	ds.Steps = stepsPart

	timePart, err := time.ParseDuration(activity2Parts[1])
	if err != nil {
		return fmt.Errorf("ошибка в данных о количестве времени %v", err)
	}
	if timePart <= 0 {
		return fmt.Errorf("количество времени должно быть больше нуля")
	}
	ds.Duration = timePart

	return nil
}

func (ds DaySteps) ActionInfo() (string, error) {
	distInKm := spentenergy.Distance(ds.Steps, ds.Height)

	totalCalories, err := spentenergy.WalkingSpentCalories(ds.Steps, ds.Weight, ds.Height, ds.Duration)
	if err != nil {
		return "", fmt.Errorf("ошибка расчёта калорий %v", err)
	}

	return fmt.Sprintf("Количество шагов: %d.\nДистанция составила %.2f км.\nВы сожгли %.2f ккал.\n",
		ds.Steps, distInKm, totalCalories), nil
}
