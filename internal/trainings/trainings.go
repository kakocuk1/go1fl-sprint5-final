package trainings

import (
	"errors"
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

func (t *Training) Parse(datastring string) (err error) { // Метод парсит строку с данными формата "3456,Ходьба,3h00m" и записывает данные в соответствующие поля структуры Training
	if datastring == "" {
		return errors.New("empty string") // замечания от автотеста
	}

	parts := strings.Split(datastring, ",")
	if len(parts) != 3 {
		return errors.New("invalid string format")
	}

	steps, err := strconv.Atoi(parts[0]) // строку в целое
	if err != nil {
		return err
	}
	if steps <= 0 {
		return errors.New("steps ammount should be positive") // замечания от автотеста
	}

	duration, err := time.ParseDuration(parts[2]) // парсим строку в часы, мин, сек
	if err != nil {
		return err
	}
	if duration <= 0 {
		return errors.New("duration should be positive") // замечания от автотеста
	}

	t.Steps = steps           // количество шагов (int)
	t.TrainingType = parts[1] // тип тренировки (string)
	t.Duration = duration     // длительность (time.Duration)

	return nil
}

func (t Training) ActionInfo() (string, error) { // метод должен возвращать строку вида... Здесь закончил 12.02
	distance := spentenergy.Distance(t.Steps, t.Height)           // вычисляем дистанцию
	speed := spentenergy.MeanSpeed(t.Steps, t.Height, t.Duration) // вычисляем среднюю скорость

	var calories float64
	var err error

	switch t.TrainingType {
	case "Бег": // перебираем варианты тренировок
		calories, err = spentenergy.RunningSpentCalories(t.Steps, t.Weight, t.Height, t.Duration)
	case "Ходьба":
		calories, err = spentenergy.WalkingSpentCalories(t.Steps, t.Weight, t.Height, t.Duration)
	default:
		return "", errors.New("неизвестный тип тренировок") // так по заданию, указать ошибку на русском
	}
	if err != nil { // проверить необходимость этой проверки!
		return "", err
	}
	return fmt.Sprintf("Тип тренировки: %s\n"+"Длительность: %.2f ч.\n"+"Дистанция: %.2f км.\n"+"Скорость: %.2f км/ч\n"+"Сожгли калорий: %.2f\n", t.TrainingType, t.Duration.Hours(), distance, speed, calories), nil
}
