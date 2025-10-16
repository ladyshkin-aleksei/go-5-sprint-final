package actioninfo

import (
	"fmt"
)

type DataParser interface {
	Parse(datastring string) error
	ActionInfo() (string, error)
}

func Info(dataset []string, dp DataParser) {
	for _, data := range dataset {
		err := dp.Parse(data)
		if err != nil {
			// Залогировать ошибку
			fmt.Println("parsing error:", err)
			continue
		}

		info, err := dp.ActionInfo()
		if err != nil {
			// Залогировать ошибку
			fmt.Println("information generation error:", err)
			continue
		}

		fmt.Println(info)
	}
}
