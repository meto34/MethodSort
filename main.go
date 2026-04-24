package main

import (
	"fmt"
	"image/color"
	"math/rand"
	"strconv"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/app"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/layout"
	"fyne.io/fyne/v2/widget"
)

func isSorted(arr []int) bool {
	fmt.Println("Падает?", arr)
	for i := 0; i < len(arr)-2; i++ {
		if arr[i] > arr[i+1] {
			return false
		}
	}
	return true
}
func insertionSortStep(arr []int, step int) {
	key := arr[step]
	j := step - 1

	// Перемещаем элементы arr[0..step-1], которые больше key, на одну позицию вперёд
	for j >= 0 && arr[j] > key {
		arr[j+1] = arr[j]
		j--
	}
	arr[j+1] = key
}
func selectionSortStep(arr []int, step int) {
	// Если шаг вышел за пределы массива, завершаем
	if step >= len(arr)-1 {
		return
	}

	// Ищем минимальный элемент в неотсортированной части массива (начиная с step, потому что до этого элемента мы все уже отсортировали)
	minIndex := step
	for j := step + 1; j < len(arr); j++ {
		if arr[j] < arr[minIndex] {
			minIndex = j
		}
	}
	if minIndex != step {
		tmp := arr[step]
		arr[step] = arr[minIndex]
		arr[minIndex] = tmp
	}
}

func bubbleSortStep(arr []int, i int, j int) bool {
	fmt.Println("bubbleSortStep", i, j)
	swapped := false
	if arr[j] > arr[j+1] {
		arr[j], arr[j+1] = arr[j+1], arr[j]
		swapped = true
	}
	fmt.Println("Тут?", swapped)

	return swapped
}

func createHighlightedRow(numbers []int, sortedUntil int, sortedColor, unsortedColor color.Color) *fyne.Container {
	row := container.New(layout.NewHBoxLayout())
	for i, num := range numbers {
		var textColor color.Color
		if i <= sortedUntil {
			textColor = sortedColor // Отсортированная часть — зелёная
		} else {
			textColor = unsortedColor // Неотсортированная часть — чёрная
		}

		text := canvas.NewText(fmt.Sprintf("%d", num), textColor)
		text.TextSize = 16
		paddedCell := container.NewPadded(text)
		row.Add(paddedCell)
	}
	return row
}
func createNumberRow(numbers []int, textColor color.Color) *fyne.Container {
	row := container.New(layout.NewHBoxLayout())
	for _, num := range numbers {
		text := canvas.NewText(fmt.Sprintf("%d", num), textColor)
		text.TextSize = 16
		paddedCell := container.NewPadded(text)
		row.Add(paddedCell)
	}
	return row
}
func openNextStepIns(step int, arraySize int, sorted []int, table *fyne.Container) func() {
	return func() {
		if step < arraySize-1 {
			step++
			// Выполняем один шаг сортировки вставками
			insertionSortStep(sorted, step)

			// Создаём строку для текущего состояния массива
			currentState := make([]int, arraySize)
			copy(currentState, sorted)

			row := createHighlightedRow(currentState, step, color.NRGBA{R: 128, G: 128, B: 128, A: 255}, color.Black)
			table.Add(row)

		}

	}
}
func openNextStepSelect(step int, arraySize int, sorted []int, table *fyne.Container) func() {
	return func() {
		if step < arraySize-1 {
			selectionSortStep(sorted, step)
			step++
			currentState := make([]int, arraySize)
			copy(currentState, sorted)
			row := createNumberRow(currentState, color.Black)
			table.Add(row)
		}
	}
}
func openNextStepBubble(i int, j int, arraySize int, sorted []int, table *fyne.Container) func() {
	return func() {
		swapped := bubbleSortStep(sorted, i, j)

		if swapped {
			currentState := make([]int, arraySize)
			copy(currentState, sorted)
			row := createNumberRow(currentState, color.Black)
			table.Add(row)
		}

		if !swapped {
			if j < arraySize-i-2 {
				j++
			} else if i < arraySize-1 {
				i++
				j = 0
			} else {
				return
			}
			openNextStepBubble(i, j, arraySize, sorted, table)()
			return
		}
		if j < arraySize-i-2 {
			j++
		} else if i < arraySize-1 {
			i++
			j = 0
		}
	}
}

func main() {
	myApp := app.New()
	myWindow := myApp.NewWindow("Наглядная сортировка")

	labelInputSize := widget.NewLabel("Введите размер массива (n):")

	input := widget.NewEntry()

	var okbtn *widget.Button

	okbtn = widget.NewButton("Подтвердить", func() {
		arraySize, err := strconv.Atoi(input.Text)
		if err != nil {
			labelInputSize.SetText("Ошибка! Введите положительное целое число n>1:")
			input.SetText("")
			return
		}
		if arraySize < 2 {
			labelInputSize.SetText("Ошибка! Введите положительное целое число n>1:")
			input.SetText("")
			return
		}
		original := make([]int, arraySize)
		for i := 0; i < arraySize; i++ {
			original[i] = rand.Intn(100) + 1
		}

		sorted := make([]int, arraySize)
		copy(sorted, original)

		// Создаём первую строку с исходными числами
		table := container.New(layout.NewVBoxLayout())
		firstRow := createNumberRow(original, color.Black)
		table.Add(firstRow)
		step := 0
		i := 0
		j := 0
		label := widget.NewLabel("Выберете метод сортировки:")
		var insertSort, selectSort, bubbleSort *widget.Button
		insertSort = widget.NewButton("Сортировка вставками", func() {
			var revealButton *widget.Button
			revealButton = widget.NewButton("Открыть следующий шаг", openNextStepIns(step, arraySize, sorted, table))
			insContent := container.NewVBox(
				revealButton,
				table,
			)
			myWindow.SetContent(insContent)
		})
		selectSort = widget.NewButton("Сортировка поиском минимального элемента", func() {
			var revealButton *widget.Button

			revealButton = widget.NewButton("Открыть следующий шаг", openNextStepSelect(step, arraySize, sorted, table))
			selectContent := container.NewVBox(
				revealButton,
				table,
			)
			myWindow.SetContent(selectContent)

		})

		bubbleSort = widget.NewButton("Сортировка пузырьком", func() {
			var revealButton *widget.Button

			revealButton = widget.NewButton("Открыть следующий шаг", openNextStepBubble(i, j, arraySize, sorted, table))
			selectContent := container.NewVBox(
				revealButton,
				table,
			)
			myWindow.SetContent(selectContent)
		})

		//вывод всех кнопок тут
		mainContent := container.NewVBox(
			label,
			insertSort,
			selectSort,
			bubbleSort,
		)
		myWindow.SetContent(mainContent)

	})

	content := container.NewVBox(
		labelInputSize,
		input,
		okbtn,
	)
	myWindow.SetContent(content)
	myWindow.Resize(fyne.NewSize(800, 400))
	myWindow.ShowAndRun()
}
