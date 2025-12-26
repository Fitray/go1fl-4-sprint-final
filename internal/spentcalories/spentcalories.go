package spentcalories

import (
	"fmt"
	"log"
	"strconv"
	"strings"
	"time"
)

// Основные константы, необходимые для расчетов.
const (
	lenStep                    = 0.65 // средняя длина шага.
	mInKm                      = 1000 // количество метров в километре.
	minInH                     = 60   // количество минут в часе.
	stepLengthCoefficient      = 0.45 // коэффициент для расчета длины шага на основе роста.
	walkingCaloriesCoefficient = 0.5  // коэффициент для расчета калорий при ходьбе
)

func parseTraining(data string) (int, string, time.Duration, error) {
	dataSplit := strings.Split(data, ",")
	if len(dataSplit) != 3 {
		return 0, "", time.Duration(0), fmt.Errorf("Некорректный ввод данных!")
	}

	steps, err := strconv.Atoi(dataSplit[0])
	if err != nil {
		return 0, "", time.Duration(0), err
	}
	if steps <= 0 {
		return 0, "", time.Duration(0), fmt.Errorf("Кол-во шагов должно быть больше 0!")
	}

	dur, err := time.ParseDuration(dataSplit[2])
	if err != nil {
		return 0, "", time.Duration(0), err
	}
	if dur.Hours() <= 0 || dur.Minutes() <= 0 || dur.Seconds() <= 0 {
		return 0, "", time.Duration(0), fmt.Errorf("Продолжительность должна быть больше 0!")
	}

	return steps, dataSplit[1], dur, nil
}

func distance(steps int, height float64) float64 {
	length := height * stepLengthCoefficient
	return float64(steps) * length / float64(mInKm)
}

func meanSpeed(steps int, height float64, duration time.Duration) float64 {
	if duration.Hours() <= 0 {
		return 0
	}

	dist := distance(steps, height)
	return dist / duration.Hours()
}

func TrainingInfo(data string, weight, height float64) (string, error) {
	var (
		str      string
		err      error
		calories float64
	)

	steps, action, dur, err := parseTraining(data)
	if err != nil {
		log.Println(err)
		return str, err
	}

	switch action {
	case "Ходьба":
		calories, err = WalkingSpentCalories(steps, weight, height, dur)
	case "Бег":
		calories, err = RunningSpentCalories(steps, weight, height, dur)
	default:
		err = fmt.Errorf("неизвестный тип тренировки")
	}

	if err != nil {
		log.Println(err)
	} else {
		str = fmt.Sprintf(
			"Тип тренировки: %s\n"+
				"Длительность: %.2f ч.\n"+
				"Дистанция: %.2f км.\n"+
				"Скорость: %.2f км/ч\n"+
				"Сожгли калорий: %.2f\n",
			action, dur.Hours(), distance(steps, height), meanSpeed(steps, height, dur), calories)
	}

	return str, err
}

func RunningSpentCalories(steps int, weight, height float64, duration time.Duration) (float64, error) {
	if steps <= 0 {
		return 0, fmt.Errorf("Кол-во шагов должно быть больше 0!")
	}

	if weight <= 0 || height <= 0 {
		return 0, fmt.Errorf("Вес и рост должны быть больше 0!")
	}

	if duration.Hours() <= 0 || duration.Minutes() <= 0 || duration.Seconds() <= 0 {
		return 0, fmt.Errorf("Продолжительность должна быть больше 0!")
	}

	mean := meanSpeed(steps, height, duration)

	return weight * mean * duration.Minutes() / float64(minInH), nil
}

func WalkingSpentCalories(steps int, weight, height float64, duration time.Duration) (float64, error) {
	calories, err := RunningSpentCalories(steps, weight, height, duration)
	if err != nil {
		return 0, err
	}

	return calories * walkingCaloriesCoefficient, nil
}
