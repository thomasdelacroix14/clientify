package view

import (
	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/widget"
)

func Show_stocks() fyne.CanvasObject {
	return Layout(widget.NewLabel("Gestion des stocks"))
}
