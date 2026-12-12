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
	"fyne.io/fyne/v2/layout"
	"fyne.io/fyne/v2/widget"
)

func Mdp_oublie(win fyne.Window) fyne.CanvasObject {
	email_title := canvas.NewText("E-mail :", color.White)
	email_title.TextSize = 22

	email := widget.NewEntry()
	email.SetPlaceHolder("Email")

	new_password_title := canvas.NewText("Nouveau mot de passe :", color.White)
	new_password_title.TextSize = 22

	new_password := widget.NewPasswordEntry()
	new_password.SetPlaceHolder("Nouveau mot de passe")

	conf_new_password_title := canvas.NewText("Confirmation du nouveau mot de passe :", color.White)
	conf_new_password_title.TextSize = 22

	conf_new_password := widget.NewPasswordEntry()
	conf_new_password.SetPlaceHolder("Confirmation du ouveau mot de passe")

	button := widget.NewButton("Valider", func() {
		user := map[string]string{
			"email":    email.Text,
			"password": conf_new_password.Text,
		}

		jsonData, _ := json.Marshal(user)
		req, err := http.NewRequest(http.MethodPatch,
			"http://localhost:5000/api/utilisateur/update",
			bytes.NewBuffer(jsonData),
		)
		if err != nil {
			return
		}

		req.Header.Set("Content-Type", "application/json")

		resp, err := http.DefaultClient.Do(req)

		if resp.StatusCode >= 200 && resp.StatusCode < 300 {
			win.SetContent(Connexion(win))
		} else {
			dialog.ShowInformation("Mot de passe oublié", "Erreur dans la création du nouveau mot de passe.", win)
		}

		defer resp.Body.Close()
	})

	form := container.NewVBox(
		email_title,
		email,
		new_password_title,
		new_password,
		conf_new_password_title,
		conf_new_password,
		button,
	)

	return container.New(layout.NewCustomPaddedLayout(300, 300, 600, 600), form)
}
