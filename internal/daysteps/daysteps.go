package daysteps

import (
	"errors"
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
	// TODO: реализовать функцию
	dataPack := strings.Split(data, ",")

	if len(dataPack) != 2 {
		return 0, 0, errors.New("количество значений должно равняться двум")
	}

	steps, err := strconv.Atoi(dataPack[0])
	if err != nil {
		return 0, 0, errors.New("неверное значение шагов")
	}
	if steps <= 0 {
		return 0, 0, errors.New("количество шагов должно быть больше нуля")
	}

	duration, err := time.ParseDuration(strings.TrimSpace(dataPack[1]))
	if err != nil {
		return 0, 0, errors.New("неверная продолжительность")
	}

	if duration <= 0 {
		return 0, 0, errors.New("продолжительность должна быть больше нуля")
	}
	return steps, duration, nil
}

func DayActionInfo(data string, weight, height float64) string {
	// TODO: реализовать функцию
	steps, duration, err := parsePackage(data)
	if err != nil {
		log.Print("неправильный формат данных")
		return ""
	}

	distance := stepLength * float64(steps)
	km := distance / mInKm

	burnt, _ := spentcalories.WalkingSpentCalories(steps, weight, height, duration)

	result := fmt.Sprintf(
		"Количество шагов: %d.\nДистанция составила %.2f км.\nВы сожгли %.2f ккал.\n",
		steps,
		km,
		burnt)

	return result
}
