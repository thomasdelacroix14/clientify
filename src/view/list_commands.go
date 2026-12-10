package view

import (
	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/widget"
)

func Show_list_commands() fyne.CanvasObject {
	return Layout(widget.NewLabel("Gestion des commandes"))
}
