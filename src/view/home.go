package view

import (
	"image/color"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
)

func Home() fyne.CanvasObject {
	title := canvas.NewText("Accueil", color.White)
	title.TextSize = 24

	form := container.NewVBox(
		title,
	)

	return container.NewCenter(form)
}
