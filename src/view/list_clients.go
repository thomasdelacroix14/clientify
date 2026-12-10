package view

import (
	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/widget"
)

func Show_list_clients() fyne.CanvasObject {
	return Layout(widget.NewLabel("Gestion des clients"))
}
