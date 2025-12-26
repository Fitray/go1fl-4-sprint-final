package daysteps

import (
	"fmt"
	"log"
	"strconv"
	"strings"
	"time"

	"github.com/Yandex-Practicum/tracker/internal/spentcalories"
)

const (
	// Длина одного шага в метрах
	stepLength = 0.65
	// Количество метров в одном километре
	mInKm = 1000
)

func parsePackage(data string) (int, time.Duration, error) {
	dataSplit := strings.Split(data, ",")
	if len(dataSplit) != 2 {
		return 0, time.Duration(0), fmt.Errorf("Некорректный ввод данных!")
	}

	steps, err := strconv.Atoi(dataSplit[0])
	if err != nil {
		return 0, time.Duration(0), err
	}

	if steps <= 0 {
		return 0, time.Duration(0), fmt.Errorf("Количество шагов должно быть больше 0!")
	}

	dur, err := time.ParseDuration(dataSplit[1])
	if err != nil {
		return 0, time.Duration(0), err
	}

	if dur.Hours() <= 0 || dur.Minutes() <= 0 || dur.Seconds() <= 0 {
		return 0, time.Duration(0), fmt.Errorf("Продолжительность должна быть больше 0!")
	}

	return steps, dur, nil
}

func DayActionInfo(data string, weight, height float64) string {
	steps, dur, err := parsePackage(data)
	if err != nil {
		log.Println(err)
		return ""
	}

	if steps <= 0 {
		return ""
	}

	dist := stepLength * float64(steps) / mInKm
	calories, err := spentcalories.WalkingSpentCalories(steps, weight, height, dur)

	if err != nil {
		log.Println(err)
		return ""
	}

	return fmt.Sprintf(
		"Количество шагов: %d.\n"+
			"Дистанция составила %.2f км.\n"+
			"Вы сожгли %.2f ккал.\n", steps, dist, calories)
}
