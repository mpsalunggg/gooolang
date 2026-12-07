package main

import (
	"fmt"
	"reflect"
)

type Sample struct {
	Name string
}

type Person struct {
	Name string
	Age  int
}

func readFile(value any) {
	var valueType reflect.Type = reflect.TypeOf(value)
	fmt.Println("Type name", valueType.Name())

	for i := 0; i < valueType.NumField(); i++ {
		var valField reflect.StructField = valueType.Field(i)

		fmt.Println(valField.Name, "with type: ", valField.Type)
	}

}

type Example struct {
	Name string `required:"true" max:"10"`
}

type FormData struct {
	Fullname string `required:"true" max:"10"`
	Lastname string `required:"true" max:"10"`
}

func IsValid(val interface{}) (res bool) {
	res = true

	t := reflect.TypeOf(val)

	for i := 0; i < t.NumField(); i++ {
		f := t.Field(i)
		if f.Tag.Get("required") == "true" {
			data := reflect.ValueOf(val).Field(i).Interface()
			res = data != ""

			if res == false {
				return res
			}
		}
	}

	return res

}

func main() {
	readFile(Sample{"Mps"})
	readFile(Person{"mps", 21})

	sample := Example{"mpssss"}
	sampleType := reflect.TypeOf(sample)
	structField := sampleType.Field(0)
	required := structField.Tag.Get("required")

	fmt.Println(reflect.TypeOf(required))

	var res bool = IsValid(FormData{
		Fullname: "asdasd",
		Lastname: "asdasd",
	})

	fmt.Println(res)
}
