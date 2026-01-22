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
	// TODO: добавить поля
	Steps                 int           // количество шагов, проделанных за тренировку
	TrainingType          string        // тип тренировки (бег или ходьба)
	Duration              time.Duration // длительность тренировки (не float64)
	personaldata.Personal               // встроенная (эмбеддинг) структура Personal из пакета personaldata, у которой есть метод Print()
}

func (t *Training) Parse(datastring string) error {
	// TODO: реализовать функцию
	splitString := strings.Split(datastring, ",") // разделяем строку натрое
	if len(splitString) != 3 {
		return errors.New("число входящих данных метода Parse не равно 3")
	}

	steps, err := strconv.Atoi(splitString[0]) // получаем число шагов, int, error
	if err != nil {
		return err // ошибка преобразования строки в число шагов
	}
	if steps <= 0 {
		return errors.New("неположительное число шагов")
	}
	t.Steps = steps // количество шагов - в структуру

	t.TrainingType = splitString[1] // вторую часть не преобразовываем, т.к. она изначально нужного типа, string
	// тип тренировки - в структуру

	duration, err := time.ParseDuration(splitString[2]) // получаем длительность, time.Duration, error
	if err != nil {
		return err // ошибка преобразования строки в интервал
	}

	if duration <= 0 {
		return errors.New("неположительная длительность")
	}
	t.Duration = duration // длительность тренировки (тип time.Duration) - в структуру
	return nil            // внесли все данные в структуру, возвращаем nil
}

func (t Training) ActionInfo() (string, error) {
	// TODO: реализовать функцию
	way := spentenergy.Distance(t.Steps, t.Height)                 // дистанция в километрах, float64
	mSpeed := spentenergy.MeanSpeed(t.Steps, t.Height, t.Duration) // скорость (средняя) в километрах в час, float64

	switch t.TrainingType {
	case "бег", "Бег": // строка по бегу
		durHours := t.Duration.Hours() // длительность в часах (исп. метод Hours()), float64

		calories, err := spentenergy.RunningSpentCalories(t.Steps, t.Weight, t.Height, t.Duration) // количество потраченных калорий, float64, error
		if err != nil {
			return "", err // возврат пустой строки и ошибки, возвращённой функцией spentenergy.RunningSpentCalories
		}

		output := fmt.Sprintf("Тип тренировки: %s\nДлительность: %.2f ч.\nДистанция: %.2f км.\nСкорость: %.2f км/ч\nСожгли калорий: %.2f\n", t.TrainingType, durHours, way, mSpeed, calories)
		return output, nil // возвращаем сформированную строку и nil
	case "ходьба", "Ходьба": // строка по ходьбе
		durHours := t.Duration.Hours() // длительность в часах (исп. метод Hours(), float64

		calories, err := spentenergy.WalkingSpentCalories(t.Steps, t.Weight, t.Height, t.Duration) // количество потраченных калорий, float64, error
		if err != nil {
			return "", err // возврат пустой строки и ошибки, возвращённой функцией spentenergy.WalkingSpentCalories
		}

		output := fmt.Sprintf("Тип тренировки: %s\nДлительность: %.2f ч.\nДистанция: %.2f км.\nСкорость: %.2f км/ч\nСожгли калорий: %.2f\n", t.TrainingType, durHours, way, mSpeed, calories)
		return output, nil // возвращаем сформированную строку и nil
	default:
		return "", errors.New("неизвестный тип тренировки")
	}
}
