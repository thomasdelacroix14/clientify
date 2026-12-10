package view

import (
	"image/color"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/widget"
)

func Show_list_clients() fyne.CanvasObject {
	title := canvas.NewText("Gestion des clients", color.White)
	title.TextSize = 24

	add := widget.NewButton("Ajouter un client", func() { Add_client() })

	head := container.NewHBox(
		title,
		add,
	)

	form := container.NewVBox(
		head,
	)

	return container.NewCenter(form)
}
