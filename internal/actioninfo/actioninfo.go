package actioninfo

import (
	"fmt"
	"log"
)

type DataParser interface {
	Parse(s string) (err error)
	ActionInfo() (string, error)
}

func Info(dataset []string, dp DataParser) {
	for i, sliceInput := range dataset {
		errInput := dp.Parse(sliceInput)
		if errInput != nil {
			log.Printf("ошибка разделения данных дневной активности в строке %d: %v\n", i+1, errInput)
			continue
		}

		totalInfo, err := dp.ActionInfo()
		if err != nil {
			log.Printf("ошибка вывода информации об активности %v\n", err)
			continue
		}

		fmt.Println(totalInfo)
	}
}
