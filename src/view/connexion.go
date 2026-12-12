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

func Connexion(win fyne.Window) fyne.CanvasObject {
	signin := canvas.NewText("Se connecter", color.White)
	signin.TextSize = 22

	username := widget.NewEntry()
	username.SetPlaceHolder("E-mail")

	password := widget.NewPasswordEntry()
	password.SetPlaceHolder("Mot de passe")

	username_title := canvas.NewText("Nom d'utilisateur :", color.White)
	username_title.TextSize = 20

	password_title := canvas.NewText("Mot de passe :", color.White)
	password_title.TextSize = 20

	button := widget.NewButton("Se connecter", func() {
		user := map[string]string{
			"email":    username.Text,
			"password": password.Text,
		}

		jsonData, _ := json.Marshal(user)
		resp, err := http.Post(
			"http://localhost:5000/api/utilisateur/login",
			"application/json",
			bytes.NewBuffer(jsonData),
		)
		if err != nil {
			return
		}

		if resp.StatusCode >= 200 && resp.StatusCode < 300 {
			win.SetContent(Layout(Home()))
		} else {
			dialog.ShowInformation("Connexion", "Email ou mot de passe incorrect.", win)
		}

		defer resp.Body.Close()
	})

	button_mdp := widget.NewButton("Mot de passe oublié", func() {
		win.SetContent(Mdp_oublie(win))
	})

	form := container.NewVBox(
		signin,
		username_title,
		username,
		password_title,
		password,
		button,
		button_mdp,
	)

	return container.NewCenter(form)
}
