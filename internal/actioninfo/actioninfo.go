package actioninfo /* Пакет реализует вывод общей информации обо всех тренировках и прогулках. В пакете будет создан интерфейс, который будет содержать
два метода: Parse() и ActionInfo(), и функция, в которую будут передаваться слайсы со строками данных и экземпляры ваших структур Training и DaySteps. */

import (
	"log"
)

type DataParser interface { // интерфейс объявляет сигнатуры методов Parse() и ActionInfo()
	Parse(string) error
	ActionInfo() (string, error) // из daysteps
}

func Info(dataset []string, dp DataParser) { // Функция принимает слайс строк с данными (dataset) о тренировках или прогулках и экземпляр одной из ваших структур Training или DaySteps
	for _, data := range dataset { // проверяем каждый входной элемент
		if err := dp.Parse(data); err != nil {
			log.Println("error parsing of input value", err) // логируем и переходим к след.
			continue
		}

		info, err := dp.ActionInfo()
		if err != nil {
			log.Println("error of creating activity information", err)
			continue
		}
		log.Println(info)
	}
}
