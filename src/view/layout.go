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

	var connected_user string
	var auth_btn *widget.Button
	var refresh_btn func()

	refresh_btn = func() {
		if connected_user != "" {
			auth_btn.SetText(connected_user)
			auth_btn.OnTapped = func() {
				connected_user = ""
				refresh_btn()
			}
		} else {
			auth_btn.SetText("Connexion")
			connected_user = ""
			refresh_btn()
		}
		auth_btn.Refresh()

	}

	auth_btn = widget.NewButton("Connexion", nil)
	//var nav *container.Navigation

	navbar := container.NewHBox(
		widget.NewButton("Acceuil", func() {}),
		widget.NewButton("Client", func() {}),
		widget.NewButton("Commande", func() {}),
		widget.NewButton("stocks", func() {}),
		auth_btn,
	)

	//nav = container.NewNavigation(navbar)

	page := container.NewVBox(
		navbar,
		content,
	)

	return container.NewStack(bg, page)
}
