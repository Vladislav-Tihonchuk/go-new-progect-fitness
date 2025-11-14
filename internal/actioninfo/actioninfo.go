package actioninfo

import (
	"fmt"
	"log"
)

type DataParser interface {
	// TODO: добавить методы
	Parse(datastring string) error
	ActionInfo() (string, error)
}

func Info(dataset []string, dp DataParser) {
	// TODO: реализовать функцию
	for _, d := range dataset {
		err := dp.Parse(d)
		if err != nil {
			log.Printf("ошибка парсинга: %v", err)
			continue
		}

		info, err := dp.ActionInfo()
		if err != nil {
			log.Printf("Ошибка получения информации об активности: %v", err)
			continue
		}
		fmt.Println(info)
	}

}
