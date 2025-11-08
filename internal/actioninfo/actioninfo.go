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
		log.Printf("Warning: empty dataset provided")
		return
	}

	for _, v := range dataset {
		err := dp.Parse(v)
		if err != nil {
			log.Printf("Error parsing data '%s': %v", v, err)
			continue
		}
		
		result, err := dp.ActionInfo()
		if err != nil {
			log.Printf("Error getting action info: %v", err)
			continue
		}

		fmt.Println(result)
	}
}
