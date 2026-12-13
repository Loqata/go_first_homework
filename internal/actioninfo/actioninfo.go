package actioninfo

import (
	"fmt"
	"log"
)

// DataParser описывает типы, которые умеют парсить строку
// и возвращать информацию об активности.
type DataParser interface {
	Parse(datastring string) error
	ActionInfo() (string, error)
}

// Info парсит каждую строку из dataset и выводит информацию об активности.
func Info(dataset []string, dp DataParser) {
	for _, v := range dataset {
		if err := dp.Parse(v); err != nil {
			log.Println(err)
			continue
		}

		info, err := dp.ActionInfo()
		if err != nil {
			log.Println(err)
			continue
		}

		fmt.Println(info)
	}
}