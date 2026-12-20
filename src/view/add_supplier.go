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

func Add_supplier() fyne.CanvasObject {
	add_supplier_title := canvas.NewText("Ajouter un fournisseur", color.White)
	add_supplier_title.TextSize = 22

	lastname_title := canvas.NewText("Nom : ", color.White)
	lastname_title.TextSize = 20
	lastname := widget.NewEntry()
	lastname.SetPlaceHolder("")

	numero_title := canvas.NewText("N° téléphone : ", color.White)
	numero_title.TextSize = 20
	numero := widget.NewEntry()
	numero.SetPlaceHolder("")

	email_title := canvas.NewText("E-mail : ", color.White)
	email_title.TextSize = 20
	email := widget.NewEntry()
	email.SetPlaceHolder("")

	product_title := canvas.NewText("Produit vendu : ", color.White)
	product_title.TextSize = 20
	product := widget.NewEntry()
	product.SetPlaceHolder("")

	quantity_title := canvas.NewText("Quantité : ", color.White)
	quantity_title.TextSize = 20
	quantity := widget.NewEntry()
	quantity.SetPlaceHolder("")

	price_title := canvas.NewText("Prix : ", color.White)
	price_title.TextSize = 20
	price := widget.NewEntry()
	price.SetPlaceHolder("")

	content := container.NewStack()
	back := widget.NewButton("Retour", func() {
		fyne.Do(func() {
			view := Show_list_fournisseurs()
			content.Objects = []fyne.CanvasObject{view}
			content.Refresh()
		})
	})

	title := container.NewHBox(add_supplier_title, layout.NewSpacer(), back)

	button := widget.NewButton("Ajouter un fournisseur", func() {
		fournisseur := map[string]string{
			"nom":      lastname.Text,
			"numero":   numero.Text,
			"email":    email.Text,
			"produit":  product.Text,
			"quantite": quantity.Text,
			"prix":     price.Text,
		}

		jsonData, _ := json.Marshal(fournisseur)
		resp, err := http.Post(
			"http://localhost:5000/api/fournisseur/create",
			"application/json",
			bytes.NewBuffer(jsonData),
		)
		if err != nil {
			return
		}

		defer resp.Body.Close()

		if resp.StatusCode >= 200 && resp.StatusCode < 300 {
			fyne.Do(func() {
				view := Show_list_fournisseurs()
				content.Objects = []fyne.CanvasObject{view}
				content.Refresh()
			})
		} else {
			dialog.ShowInformation("Ajout fournisseur", "Erreur lors de la création du fournisseur.", nil)
		}
	})

	grid := container.New(layout.NewFormLayout(),
		lastname_title, lastname,
		numero_title, numero,
		email_title, email,
		product_title, product,
		quantity_title, quantity,
		price_title, price,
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
