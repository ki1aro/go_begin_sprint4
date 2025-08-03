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
	parsedSlice := strings.Split(data, ",")
	if len(parsedSlice) != 2 {
		return 0, 0, fmt.Errorf("некорректные данные, длинна массива не ровна 2-м")
	}

	step, err := strconv.Atoi(parsedSlice[0])
	if err != nil {
		return 0, 0, err
	}

	if step <= 0 {
		return 0, 0, fmt.Errorf("количество шагов не может быть меньше 0")
	}

	walkTime, err := time.ParseDuration(parsedSlice[1])
	if err != nil {
		return 0, 0, err
	}

	if walkTime <= 0 {
		return 0, 0, fmt.Errorf("время прогулки не может быть меньше 0")
	}

	return step, walkTime, nil
}

func DayActionInfo(data string, weight, height float64) string {
	step, walkTime, err := parsePackage(data)
	if err != nil {
		log.Println(err)
		return ""
	}

	dist := float64(step) * stepLength / mInKm

	walkCalories, err := spentcalories.WalkingSpentCalories(step, weight, height, walkTime)
	if err != nil {
		log.Println(err)
		return ""
	}
	output := fmt.Sprintf("Количество шагов: %d.\nДистанция составила %.2f км.\nВы сожгли %.2f ккал.\n", step, dist, walkCalories)

	return output
}
