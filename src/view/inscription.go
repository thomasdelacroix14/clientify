package view

import (
	"bytes"
	"encoding/json"
	"image/color"
	"net/http"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/widget"
)

func Inscription(win fyne.Window) fyne.CanvasObject {
	signup := canvas.NewText("S'inscrire", color.White)
	signup.TextSize = 22

	username := widget.NewEntry()
	username.SetPlaceHolder("E-mail")

	password := widget.NewPasswordEntry()
	password.SetPlaceHolder("Mot de passe")

	username_title := canvas.NewText("Nom d'utilisateur :", color.White)
	username_title.TextSize = 20

	password_title := canvas.NewText("Mot de passe :", color.White)
	password_title.TextSize = 20

	button := widget.NewButton("S'inscrire", func() {
		user := map[string]string{
			"email":    username.Text,
			"password": password.Text,
		}

		jsonData, _ := json.Marshal(user)
		resp, err := http.Post(
			"http://localhost:5000/api/utilisateur/create",
			"application/json",
			bytes.NewBuffer(jsonData),
		)
		if err != nil {
			return
		}

		if resp.StatusCode >= 200 && resp.StatusCode < 300 {
			win.SetContent(Connexion(win))
		} else {
			dialog.ShowInformation("Inscription", "Erreur lors de la création de votre compte.", win)
		}

		defer resp.Body.Close()
	})

	form := container.NewVBox(
		signup,
		username_title,
		username,
		password_title,
		password,
		button,
	)

	return container.NewCenter(form)
}
