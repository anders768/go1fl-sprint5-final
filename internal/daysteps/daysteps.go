package daysteps

import (
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/Yandex-Practicum/tracker/internal/personaldata"
	"github.com/Yandex-Practicum/tracker/internal/spentenergy"
)

type DaySteps struct {
	// TODO: добавить поля
	Steps                 int           // количество шагов, проделанных за тренировку
	Duration              time.Duration // длительность прогулки (не float64)
	personaldata.Personal               // встроенная (эмбеддинг) структура Personal из пакета personaldata, у которой есть метод Print()
}

func (ds *DaySteps) Parse(datastring string) error {
	// TODO: реализовать функцию
	splitString := strings.Split(datastring, ",") // разделяем строку надвое
	if len(splitString) != 2 {
		return errors.New("число входящих данных метода Parse не равно 2")
	}

	steps, err := strconv.Atoi(splitString[0]) // получаем число шагов, int, error
	if err != nil {
		return err // ошибка преобразования строки в число шагов
	}
	if steps <= 0 {
		return errors.New("неположительное число шагов")
	}
	ds.Steps = steps // количество шагов - в структуру

	duration, err := time.ParseDuration(splitString[1]) // получаем длительность, time.Duration, error
	if err != nil {
		return err // ошибка преобразования строки в интервал
	}

	if duration <= 0 {
		return errors.New("неположительная длительность")
	}
	ds.Duration = duration // длительность прогулки (тип time.Duration) - в структуру
	return nil             // внесли все данные в структуру, возвращаем nil
}

func (ds DaySteps) ActionInfo() (string, error) {
	// TODO: реализовать функцию
	way := spentenergy.Distance(ds.Steps, ds.Height) // дистанция в километрах, float64

	calories, err := spentenergy.WalkingSpentCalories(ds.Steps, ds.Weight, ds.Height, ds.Duration) // количество потраченных калорий, float64, error
	if err != nil {
		return "", err // возврат пустой строки и ошибки, возвращённой функцией spentenergy.WalkingSpentCalories
	}

	output := fmt.Sprintf("Количество шагов: %d.\nДистанция составила %.2f км.\nВы сожгли %.2f ккал.\n", ds.Steps, way, calories)
	return output, nil // возвращаем сформированную строку и nil
}
