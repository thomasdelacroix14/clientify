package view

import (
	"image/color"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/widget"
)

func Connexion() fyne.CanvasObject {
	signin := canvas.NewText("Se connecter", color.White)
	signin.TextSize = 22

	username := widget.NewEntry()
	username.SetPlaceHolder("E-mail")

	password := widget.NewPasswordEntry()
	password.SetPlaceHolder("")

	username_title := canvas.NewText("Nom d'utilisateur :", color.White)
	username_title.TextSize = 20

	password_title := canvas.NewText("Mot de passe :", color.White)
	password_title.TextSize = 20

	button := widget.NewButton("Valider", func() {

	})

	form := container.NewVBox(
		signin,
		username_title,
		username,
		password_title,
		password,
		button,
	)

	return container.NewCenter(form)
}
