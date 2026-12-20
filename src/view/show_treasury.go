package view

import (
	"image/color"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
)

func Show_treasury() fyne.CanvasObject {
	title := canvas.NewText("Gestion des stocks", color.White)
	title.TextSize = 24

	return title
}
