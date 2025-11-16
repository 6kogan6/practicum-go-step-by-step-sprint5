package actioninfo

import (
	"fmt"
	"log"
)

type DataParser interface {
	Parse(string) error
	ActionInfo() (string, error)
}

func Info(dataset []string, dp DataParser) {

	if len(dataset) == 0 {
		return
	}

	for _, dataString := range dataset {
		err := dp.Parse(dataString)
		if err != nil {
			log.Println(err)
			continue
		}
	}

	result, err := dp.ActionInfo()
	if err != nil {
		log.Println(err)
		return
	}

	fmt.Println(result)

}
