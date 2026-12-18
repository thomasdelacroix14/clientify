package view

import (
	"image/color"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/layout"
	"fyne.io/fyne/v2/widget"
)

func Add_command() fyne.CanvasObject {
	add_command_title := canvas.NewText("Ajouter une commande", color.White)
	add_command_title.TextSize = 22

	content := container.NewStack()
	back := widget.NewButton("Retour", func() {
		fyne.Do(func() {
			view := Show_list_commands()
			content.Objects = []fyne.CanvasObject{view}
			content.Refresh()
		})
	})

	title := container.NewHBox(add_command_title, layout.NewSpacer(), back)

	form := container.NewVBox(
		title,
	)
}
