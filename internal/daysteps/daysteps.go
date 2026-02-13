package daysteps // В этом пакете реализуется функционал для парсинга строки с данными о прогулках и формирования строки с информацией о них

import (
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/Yandex-Practicum/tracker/internal/personaldata"
	"github.com/Yandex-Practicum/tracker/internal/spentenergy"
)

type DaySteps struct { // все необходимые данные о дневных прогулках: количество шагов, длительность, а также данные из структуры personaldata.Personal, то есть имя, вес и рост пользователя
	Steps    int
	Duration time.Duration
	personaldata.Personal
}

func (ds *DaySteps) Parse(datastring string) (err error) { // Метод парсит строку с данными формата "678,0h50m" и записывает данные в соответствующие поля структуры, используем указатель, чтобы изменения сохранились и изменилась ориг. структура
	if datastring == "" {
		return errors.New("empty string") // замечания от автотеста
	}

	part := strings.Split(datastring, ",")
	if len(part) != 2 { // проверили что в строке есть 2 части
		return errors.New("invalid string format")
	}

	steps, err := strconv.Atoi(part[0]) // обрабатываем шаги
	if err != nil {
		return err
	}
	if steps <= 0 {
		return errors.New("steps ammount should be positive") // замечания от автотеста
	}
	duration, err := time.ParseDuration(part[1]) // обрабатываем длительность
	if err != nil {
		return err
	}
	if duration <= 0 {
		return errors.New("duration should be positive") // замечания от автотеста
	}

	ds.Steps = steps       // записали после парсинга шаги
	ds.Duration = duration // записали после парсинга длительность

	return nil
}

func (ds DaySteps) ActionInfo() (string, error) { // метод формирует и возвращает строку с данными о прогулке
	distance := spentenergy.Distance(ds.Steps, ds.Height) // вычисляем дистанцию, могу ли я использовать функцию spentEnergy?

	calories, err := spentenergy.WalkingSpentCalories(ds.Steps, ds.Weight, ds.Height, ds.Duration) // в задании прогулка, поэтому используем walking для расчета калорий
	if err != nil {
		return "", err
	}
	return fmt.Sprintf("Количество шагов: %d.\n"+"Дистанция составила %.2f км.\n"+"Вы сожгли %.2f ккал.\n", ds.Steps, distance, calories), nil
}
