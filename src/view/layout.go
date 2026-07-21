package view

import (
	"image/color"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/widget"
)

func Layout(content fyne.CanvasObject) fyne.CanvasObject {
	bg := canvas.NewRectangle(color.NRGBA{R: 70, G: 70, B: 70, A: 255})

	navbar := container.NewHBox(
		widget.NewButton("Acceuil", func() {}),
		widget.NewButton("Client", func() {}),
		widget.NewButton("Commande", func() {}),
	)

	page := container.NewVBox(
		navbar,
		content,
	)

	return container.NewStack(bg, page)
}
