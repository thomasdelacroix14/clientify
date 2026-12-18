package view

import (
	"bytes"
	"encoding/json"
	"fmt"
	"image/color"
	"io"
	"net/http"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/layout"
	"fyne.io/fyne/v2/widget"
)

func load_infos(status *widget.Label) {
	go func() {
		resp, err := http.Get("http://localhost:5000/api/client/get")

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

		var fetched []Client
		err = json.Unmarshal(body, &fetched)
		if err != nil {
			fyne.Do(func() {
				status.SetText("Erreur JSON : " + err.Error())
			})
			return
		}
	}()
}

func Show_info_client(client Client) fyne.CanvasObject {
	status := widget.NewLabel("")

	load_infos(status)

	view_client_title := canvas.NewText("Informations client", color.White)
	view_client_title.TextSize = 22

	lastname_title := canvas.NewText("Nom : ", color.White)
	lastname_title.TextSize = 20
	lastname := widget.NewEntry()
	lastname.SetText(client.Nom)

	firstname_title := canvas.NewText("Prénom : ", color.White)
	firstname_title.TextSize = 20
	firstname := widget.NewEntry()
	firstname.SetText(client.Prenom)

	numero_title := canvas.NewText("N° téléphone : ", color.White)
	numero_title.TextSize = 20
	numero := widget.NewEntry()
	numero.SetText(client.Numero)

	email_title := canvas.NewText("E-mail : ", color.White)
	email_title.TextSize = 20
	email := widget.NewEntry()
	email.SetText(client.Email)

	address_title := canvas.NewText("Adresse : ", color.White)
	address_title.TextSize = 20
	address := widget.NewEntry()
	address.SetText(client.Adresse)

	city_title := canvas.NewText("Ville : ", color.White)
	city_title.TextSize = 20
	city := widget.NewEntry()
	city.SetText(client.Ville)

	cp_title := canvas.NewText("Code postal : ", color.White)
	cp_title.TextSize = 20
	cp := widget.NewEntry()
	cp.SetText(client.Code_postal)

	content := container.NewStack()

	back := widget.NewButton("Retour", func() {
		fyne.Do(func() {
			view := Show_list_clients()
			content.Objects = []fyne.CanvasObject{view}
			content.Refresh()
		})
	})

	title := container.NewHBox(view_client_title, layout.NewSpacer(), back)

	edit_btn := widget.NewButton("Modifier", func() {
		client := map[string]any{
			"id":          client.Id,
			"nom":         lastname.Text,
			"prenom":      firstname.Text,
			"numero":      numero.Text,
			"email":       email.Text,
			"adresse":     address.Text,
			"ville":       city.Text,
			"code_postal": cp.Text,
		}

		jsonData, _ := json.Marshal(client)
		req, err := http.NewRequest(http.MethodPut,
			"http://localhost:5000/api/client/update",
			bytes.NewBuffer(jsonData),
		)
		if err != nil {
			return
		}

		req.Header.Set("Content-Type", "application/json")
		resp, err := http.DefaultClient.Do(req)

		if resp.StatusCode >= 200 && resp.StatusCode < 300 {
			fyne.Do(func() {
				view := Show_list_clients()
				content.Objects = []fyne.CanvasObject{view}
				content.Refresh()
			})
		} else {
			dialog.ShowInformation("Modification client", "Erreur lors de la modification du client.", nil)
		}

		defer resp.Body.Close()
	})
	delete_btn := widget.NewButton("Supprimer", func() {
		url := fmt.Sprintf("http://localhost:5000/api/client/delete/%d", client.Id)
		req, err := http.NewRequest(http.MethodDelete, url, nil)

		if err != nil {
			return
		}

		req.Header.Set("Content-Type", "application/json")
		resp, err := http.DefaultClient.Do(req)

		if resp.StatusCode >= 200 && resp.StatusCode < 300 {
			fyne.Do(func() {
				view := Show_list_clients()
				content.Objects = []fyne.CanvasObject{view}
				content.Refresh()
			})
		} else {
			dialog.ShowInformation("Suppression client", "Erreur lors de la suppression du compte.", nil)
		}

		defer resp.Body.Close()
	})

	buttons := container.NewHBox(edit_btn, layout.NewSpacer(), delete_btn)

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
		buttons,
	)

	tab := container.New(layout.NewCustomPaddedLayout(100, 100, 300, 300), form)
	content.Objects = []fyne.CanvasObject{tab}

	return content
}
