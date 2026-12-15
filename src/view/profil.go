package view

import (
	"encoding/json"
	"image/color"
	"io"
	"net/http"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/layout"
	"fyne.io/fyne/v2/widget"
)

type Utilisateur struct {
	Id    int    `json:"id"`
	Email string `json:"email"`
}

func load_user(status *widget.Label) {
	go func() {
		resp, err := http.Get("http://localhost:5000/api/utilisateur/get")

		if err != nil {
			fyne.Do(func() {
				status.SetText("Erreur : " + err.Error())
			})
			return
		}

		defer resp.Body.Close()

		body, err := io.ReadAll(resp.Body)
		if err != nil {
			fyne.Do(func() {
				status.SetText("Erreur lecture : " + err.Error())
			})
			return
		}

		var fetched []Utilisateur
		err = json.Unmarshal(body, &fetched)
		if err != nil {
			fyne.Do(func() {
				status.SetText("Erreur JSON : " + err.Error())
			})
			return
		}
	}()
}

func Show_profile() fyne.CanvasObject {
	status := widget.NewLabel("")
	var user []Utilisateur
	load_user(status)

	title := canvas.NewText("Mon profil", color.White)
	title.TextSize = 22

	username_title := canvas.NewText("E-mail : ", color.White)
	username := canvas.NewText(user[1].Email, color.White)

	logout_btn := widget.NewButton("Déconnexion", func() {})

	delete_btn := widget.NewButton("Supprimer le compte", func() {

	})

	box_info := container.NewHBox(username_title, username)
	box_btn := container.NewHBox(logout_btn, delete_btn)

	form := container.NewVBox(
		title,
		box_info,
		box_btn,
	)

	return container.New(layout.NewCustomPaddedLayout(100, 100, 100, 100), form)
}
