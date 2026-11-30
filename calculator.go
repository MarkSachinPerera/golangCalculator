package main

import (
	"fmt"
	"strconv"
	"strings"
)

import (
	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/app"
	"fyne.io/fyne/v2/widget"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/canvas"
	"image/color"
)

func main() {
	app := app.New()
	window := app.NewWindow("Calculator")

	window.SetContent(widget.NewLabel("Calculator"))
	window.Resize(fyne.NewSize(400, 300))

	currNumber := ""
	firstNumber := 0.0
	secondNumber := 0.0
	currOperation := ""

	label := widget.NewLabelWithStyle(fmt.Sprintf("%s", currNumber), fyne.TextAlignLeading, fyne.TextStyle{Bold: true})
	rect := canvas.NewRectangle(color.RGBA{R: 30, G: 30, B: 30, A: 255})
	labelDisplay := container.NewMax(rect, label)
	grid := container.NewGridWithColumns(3)

	for i := 1; i <= 9; i++ {
		num := strconv.Itoa(i)
		contentbutton := widget.NewButton(num, func() {
			currNumber += num
			label.SetText(fmt.Sprintf(" %s", currNumber))
		})
		grid.Add(contentbutton)
	}

	contentbutton := widget.NewButton("0", func() {
		currNumber += "0"
		label.SetText(fmt.Sprintf(" %s", currNumber))
	})
	grid.Add(contentbutton)



	decimalButton := widget.NewButton(".", func() {

		if !strings.Contains(currNumber, ".") {
			currNumber += "."
			label.SetText(fmt.Sprintf(" %s", currNumber))
		}
	})
	grid.Add(decimalButton)


	addButton := widget.NewButton("+", func() {
		currOperation = "+"
		firstNumber, _ = strconv.ParseFloat(currNumber, 64)
		currNumber = ""
		label.SetText(fmt.Sprintf(" %s", currNumber))
	})

	subtractButton := widget.NewButton("-", func() {
		currOperation = "-"
		firstNumber, _ = strconv.ParseFloat(currNumber, 64)
		currNumber = ""
		label.SetText(fmt.Sprintf(" %s", currNumber))
	})

	multiplyButton := widget.NewButton("*", func() {
		currOperation = "*"
		firstNumber, _ = strconv.ParseFloat(currNumber, 64)
		currNumber = ""
		label.SetText(fmt.Sprintf(" %s", currNumber))
	})

	divideButton := widget.NewButton("/", func() {
		currOperation = "/"
		firstNumber, _ = strconv.ParseFloat(currNumber, 64)
		currNumber = ""
		label.SetText(fmt.Sprintf(" %s", currNumber))
	})

	enterButton := widget.NewButton("=", func() {
		if currOperation != "" {
			secondNumber, _ = strconv.ParseFloat(currNumber, 64)
			var result float64
			switch currOperation {
				case "+":
					result = add(firstNumber, secondNumber)
				case "-":
					result = subtract(firstNumber, secondNumber)
				case "*":
					result = multiply(firstNumber, secondNumber)
				case "/":
					result = divide(firstNumber, secondNumber)
			}
			label.SetText(fmt.Sprintf("Result: %f", result))
			currOperation = ""
			currNumber = ""
			firstNumber = 0.0
			secondNumber = 0.0
		}
	})
	grid.Add(enterButton)
	
	clearButton := widget.NewButton("Clear", func() {
		currNumber = ""
		label.SetText(fmt.Sprintf(" %s", currNumber))
	})

	oppButtons := container.NewVBox(addButton, subtractButton, multiplyButton, divideButton, clearButton)
	

	// window.SetContent(container.NewVBox(
	// 	label,
	// 	grid,
	// 	buttons,
	// ))

	window.SetContent(container.NewBorder(
		labelDisplay,
		nil,
		nil,
		oppButtons,
		grid,
	))

	window.ShowAndRun()

}


func add(x float64, y float64) float64 {
	return x + y
}

func subtract(x float64, y float64) float64 {
	return x-y
}

func multiply(x float64, y float64) float64 {
	return x*y
}

func divide(x float64, y float64) float64 {

	if y == 0 {
		fmt.Println("Error: Division by zero")
		return 0
	}
	return x/y
}
