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

func Add_product() fyne.CanvasObject {
	add_product_title := canvas.NewText("Ajouter un client", color.White)
	add_product_title.TextSize = 22

	product_title := canvas.NewText("Produit : ", color.White)
	product_title.TextSize = 20
	product := widget.NewEntry()
	product.SetPlaceHolder("")

	quantity_title := canvas.NewText("Quantité : ", color.White)
	quantity_title.TextSize = 20
	quantity := widget.NewEntry()
	quantity.SetPlaceHolder("")

	supplier_title := canvas.NewText("Fournisseur : ", color.White)
	supplier_title.TextSize = 20
	supplier := widget.NewEntry()
	supplier.SetPlaceHolder("")

	content := container.NewStack()
	back := widget.NewButton("Retour", func() {
		fyne.Do(func() {
			view := Show_stocks()
			content.Objects = []fyne.CanvasObject{view}
			content.Refresh()
		})
	})

	title := container.NewHBox(add_product_title, layout.NewSpacer(), back)

	button := widget.NewButton("Ajouter un produit", func() {
		produit := map[string]string{
			"nom":             product.Text,
			"quantite":        quantity.Text,
			"nom_fournisseur": supplier.Text,
		}

		jsonData, _ := json.Marshal(produit)
		resp, err := http.Post(
			"http://localhost:5000/api/produit/create",
			"application/json",
			bytes.NewBuffer(jsonData),
		)
		if err != nil {
			return
		}

		defer resp.Body.Close()

		if resp.StatusCode >= 200 && resp.StatusCode < 300 {
			fyne.Do(func() {
				view := Show_stocks()
				content.Objects = []fyne.CanvasObject{view}
				content.Refresh()
			})
		} else {
			dialog.ShowInformation("Ajout produit", "Erreur lors de la création du produit.", nil)
		}
	})

	grid := container.New(layout.NewFormLayout(),
		product_title, product,
		quantity_title, quantity,
		supplier_title, supplier,
	)

	form := container.NewVBox(
		title,
		grid,
		button,
	)

	tab := container.New(layout.NewCustomPaddedLayout(200, 200, 300, 300), form)
	content.Objects = []fyne.CanvasObject{tab}
	content.Refresh()

	return content
}
