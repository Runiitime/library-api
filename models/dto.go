package models

import (
	"encoding/json"
	"fmt"
)

type BookStatusDTO struct {
	Completed bool `json:"completed"`
}

type ErrorDTO struct {
	Message string `json:"message"`
}

func (e *ErrorDTO) String() string {
	b, err := json.MarshalIndent(e, "", "    ")

	if err != nil {
		return fmt.Sprintf("")
	}

	return string(b)
}
