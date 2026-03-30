package parser

import (
	"encoding/json"
)

func SumFromJSON(data []byte) (int, error) {
	type payload struct {
		Numbers []int `json:"numbers"`
	}

	var p payload
	err := json.Unmarshal(data, &p)

	if err != nil {
		return 0, err
	}

	counter := 0
	for _, v := range p.Numbers {
		counter += v
	}

	return counter, nil
}
