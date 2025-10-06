package main

import (
	"fmt"
	"os"
	"time"
)

type Logger interface {
	Info()
	Error()
	Debug()
}

type FileLogger struct {
	Number   int
	FileName string
	Time     time.Time
}

type ConsoleLogger struct {
	Number int
	Name   string
	Time   time.Time
}

func (c ConsoleLogger) Info() {

	fmt.Println("Лог с именем ", c.Name, " номер:", c.Number, "время:", c.Time)

}

func (c FileLogger) Info() {

	textToSave := fmt.Sprintf("%s.txt", c.FileName)
	file, err := os.Create(textToSave)
	text := fmt.Sprintf("Имя файла:%s путь:%s время:%s", c.FileName, textToSave, c.Time)

	if err != nil {
		c.Error(err)
		os.Exit(1)
	}
	defer file.Close()
	file.WriteString(text)

	fmt.Printf("Лог записан в файл: %s", textToSave)
}

func (c FileLogger) Error(err error) {

	fmt.Println("Ошибка сохранения файла: ", err)

}

func (c ConsoleLogger) Error(err error) {

	fmt.Println("Ошибка чтения лога: ", err)

}

func (c ConsoleLogger) Debug() {

	if len(c.Name) < 4 {
		fmt.Println("Имя лога не меньше 4 символов")
	}

	if c.Number == 0 {
		fmt.Println("Номер лога не может быть 0")
	}

}

func (c FileLogger) Debug() {

	if len(c.FileName) < 4 {
		fmt.Println("Имя лога не меньше 4 символов")
	}

	if c.Number == 0 {
		fmt.Println("Номер лога не может быть 0")
	}

}

func main() {

	var c ConsoleLogger
	c.Name = "Log1"
	c.Number = 1
	c.Time = time.Now()

	var f FileLogger
	f.FileName = "Log2"
	f.Number = 2
	f.Time = time.Now()

	var f1 FileLogger
	f1.FileName = "Log"
	f1.Number = 0
	f1.Time = time.Now()

	c.Info()
	c.Debug()
	f.Debug()
	fmt.Printf("Дебаг лога %s", f1.FileName)
	fmt.Println()
	f1.Debug()
	f.Info()

}
