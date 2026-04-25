package main

import (
	"encoding/json"
	"fmt"
	"os"
	"strconv"
	"strings"
)

func main() {
	res, err := os.ReadFile("data.json")

	if err != nil {
		panic(err)
	}

	type mapJson struct {
		Base  string
		Date  string
		Rates map[string]float64
	}

	var dataJson mapJson

	err = json.Unmarshal(res, &dataJson)

	if err != nil {
		panic(err)
	}

	args := os.Args

	if len(args) != 3 {
		panic(
			"The call must be made with 2 arguments.\n" +
				"e.g.: ./convert <value> <currency>",
		)
	}

	valueArg, err := strconv.ParseFloat(args[1], 64)

	if err != nil {
		panic(err)
	}

	ratesValue, ok := dataJson.Rates[strings.ToUpper(args[2])]

	if !ok {
		panic("This currency not exists in data.json")
	}

	convertedValue := valueArg * ratesValue

	fmt.Printf("%.2f", convertedValue)

}
