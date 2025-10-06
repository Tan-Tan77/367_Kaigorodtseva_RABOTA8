package main

import (
	"fmt"
)

type myErrorString struct {
	s string
}

func (e *myErrorString) Error() string {
	return e.s
}

func myNewError(text string) error {
	return &myErrorString{text}
}

func myTrimSpace(s string) string {
	start := 0
	for start < len(s) {
		r := rune(s[start])
		if r != ' ' && r != '\t' && r != '\n' && r != '\r' {
			break
		}
		start++
	}

	end := len(s)
	for end > start {
		r := rune(s[end-1])
		if r != ' ' && r != '\t' && r != '\n' && r != '\r' {
			break
		}
		end--
	}

	return s[start:end]
}

type Validator interface {
	Validate(value string) error
}

type RequiredValidator struct{}

func (rv RequiredValidator) Validate(value string) error {
	if myTrimSpace(value) == "" {
		return myNewError("обязательно")
	}
	return nil
}

type MinLengthValidator struct {
	Min int
}

func (mlv MinLengthValidator) Validate(value string) error {
	if len(value) < mlv.Min {

		return fmt.Errorf("мин. длина %d", mlv.Min)
	}
	return nil
}

type Field struct {
	Name       string
	Value      string
	Validators []Validator
}

type Form struct {
	Fields []Field
}

func (f Form) Validate() []error {
	var errs []error
	for _, field := range f.Fields {
		for _, validator := range field.Validators {
			if err := validator.Validate(field.Value); err != nil {

				errs = append(errs, myNewError(fmt.Sprintf("'%s': %s", field.Name, err.Error())))
			}
		}
	}
	return errs
}

func main() {

	regForm := Form{
		Fields: []Field{
			{
				Name:  "Имя",
				Value: "пользователь1",
				Validators: []Validator{
					RequiredValidator{},
					MinLengthValidator{Min: 3},
				},
			},
			{
				Name:  "Пароль",
				Value: "super_secret_pass",
				Validators: []Validator{
					RequiredValidator{},
					MinLengthValidator{Min: 8},
				},
			},
		},
	}

	fmt.Println("--- Валидация успешной формы ---")
	if validationErrors := regForm.Validate(); len(validationErrors) > 0 {
		for _, err := range validationErrors {
			fmt.Println(err.Error())
		}
	} else {
		fmt.Println("Форма валидна!")
	}

	invalidForm := Form{
		Fields: []Field{
			{
				Name:  "Имя",
				Value: "п",
				Validators: []Validator{
					RequiredValidator{},
					MinLengthValidator{Min: 3},
				},
			},
			{
				Name:  "Пароль",
				Value: "",
				Validators: []Validator{
					RequiredValidator{},
					MinLengthValidator{Min: 6},
				},
			},
		},
	}

	fmt.Println("--- Валидация формы с ошибками ---")
	if validationErrors := invalidForm.Validate(); len(validationErrors) > 0 {
		for _, err := range validationErrors {
			fmt.Println(err.Error())
		}
	} else {
		fmt.Println("Форма валидна!")
	}
}
