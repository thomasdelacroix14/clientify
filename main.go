package main

import (
	"clientify/src/view"
	"image/color"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/app"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/layout"
	"fyne.io/fyne/v2/widget"
)

func main() {
	application := app.NewWithID("com.clientify.app")
	win := application.NewWindow("Clientify")
	title := canvas.NewText("Bienvenue sur Clientify, le gestionnaire de client et de commande.", color.White)
	title.TextSize = 24

	signup_btn := widget.NewButton("S'inscrire", func() {
		win.SetContent(view.Inscription(win))

	})

	signin_btn := widget.NewButton("Se connecter", func() {
		win.SetContent(view.Connexion(win))
	})

	text := canvas.NewText("Déjà inscrit, connectez-vous.", color.White)
	text.TextSize = 20

	buttons := container.NewHBox(
		signup_btn,
		signin_btn,
	)

	container.NewCenter(buttons)

	form := container.NewVBox(
		title,
		buttons,
		text,
	)

	win.SetContent(container.NewStack(
		layout.NewSpacer(),
		container.NewCenter(form)),
	)

	win.Resize(fyne.NewSize(1400, 800))
	win.ShowAndRun()
}
