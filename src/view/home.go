package view

import (
	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/widget"
)

func Home() fyne.CanvasObject {
	return Layout(widget.NewLabel("Accueil"))
}
