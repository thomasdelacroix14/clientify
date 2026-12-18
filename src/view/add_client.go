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

func Add_client() fyne.CanvasObject {
	add_client_title := canvas.NewText("Ajouter un client", color.White)
	add_client_title.TextSize = 22

	lastname_title := canvas.NewText("Nom : ", color.White)
	lastname_title.TextSize = 20
	lastname := widget.NewEntry()
	lastname.SetPlaceHolder("")

	firstname_title := canvas.NewText("Prénom : ", color.White)
	firstname_title.TextSize = 20
	firstname := widget.NewEntry()
	firstname.SetPlaceHolder("")

	numero_title := canvas.NewText("N° téléphone : ", color.White)
	numero_title.TextSize = 20
	numero := widget.NewEntry()
	numero.SetPlaceHolder("")

	email_title := canvas.NewText("E-mail : ", color.White)
	email_title.TextSize = 20
	email := widget.NewEntry()
	email.SetPlaceHolder("")

	address_title := canvas.NewText("Adresse : ", color.White)
	address_title.TextSize = 20
	address := widget.NewEntry()
	address.SetPlaceHolder("")

	city_title := canvas.NewText("Ville : ", color.White)
	city_title.TextSize = 20
	city := widget.NewEntry()
	city.SetPlaceHolder("")

	cp_title := canvas.NewText("Code postal : ", color.White)
	cp_title.TextSize = 20
	cp := widget.NewEntry()
	cp.SetPlaceHolder("")

	content := container.NewStack()
	back := widget.NewButton("Retour", func() {
		fyne.Do(func() {
			view := Show_list_clients()
			content.Objects = []fyne.CanvasObject{view}
			content.Refresh()
		})
	})

	title := container.NewHBox(add_client_title, layout.NewSpacer(), back)

	button := widget.NewButton("Ajouter un client", func() {
		client := map[string]string{
			"nom":         lastname.Text,
			"prenom":      firstname.Text,
			"numero":      numero.Text,
			"email":       email.Text,
			"adresse":     address.Text,
			"ville":       city.Text,
			"code_postal": cp.Text,
		}

		jsonData, _ := json.Marshal(client)
		resp, err := http.Post(
			"http://localhost:5000/api/client/create",
			"application/json",
			bytes.NewBuffer(jsonData),
		)
		if err != nil {
			return
		}

		defer resp.Body.Close()

		if resp.StatusCode >= 200 && resp.StatusCode < 300 {
			fyne.Do(func() {
				view := Show_list_clients()
				content.Objects = []fyne.CanvasObject{view}
				content.Refresh()
			})
		} else {
			dialog.ShowInformation("Ajout client", "Erreur lors de la création du client.", nil)
		}
	})

	grid := container.New(layout.NewFormLayout(),
		lastname_title, lastname,
		firstname_title, firstname,
		numero_title, numero,
		email_title, email,
		address_title, address,
		city_title, city,
		cp_title, cp,
	)

	form := container.NewVBox(
		title,
		grid,
		button,
	)

	tab := container.New(layout.NewCustomPaddedLayout(100, 100, 300, 300), form)
	content.Objects = []fyne.CanvasObject{tab}
	content.Refresh()

	return content
}
