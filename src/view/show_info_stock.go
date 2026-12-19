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

func load_infos_stock(status *widget.Label) {
	go func() {
		resp, err := http.Get("http://localhost:5000/api/stock/get")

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

		var fetched []Produit
		err = json.Unmarshal(body, &fetched)
		if err != nil {
			fyne.Do(func() {
				status.SetText("Erreur JSON : " + err.Error())
			})
			return
		}
	}()
}

func Show_info_stock(produit Produit) fyne.CanvasObject {
	status := widget.NewLabel("")

	load_infos_stock(status)

	view_product_title := canvas.NewText("Informations Produit", color.White)
	view_product_title.TextSize = 22

	product_title := canvas.NewText("Nom : ", color.White)
	product_title.TextSize = 20
	product := widget.NewEntry()
	product.SetText(produit.Nom)

	quantity_title := canvas.NewText("Nom : ", color.White)
	quantity_title.TextSize = 20
	quantity := widget.NewEntry()
	quantity.SetText(produit.Quantite)

	supplier_title := canvas.NewText("Nom : ", color.White)
	supplier_title.TextSize = 20
	supplier := widget.NewEntry()
	supplier.SetText(produit.Nom_fournisseur)

	content := container.NewStack()
	back := widget.NewButton("Retour", func() {
		fyne.Do(func() {
			view := Show_stocks()
			content.Objects = []fyne.CanvasObject{view}
			content.Refresh()
		})
	})

	title := container.NewHBox(view_product_title, layout.NewSpacer(), back)

	edit_btn := widget.NewButton("Modifier", func() {})

	delete_btn := widget.NewButton("Supprimer", func() {})

	buttons := container.NewHBox(edit_btn, layout.NewSpacer(), delete_btn)

	grid := container.New(layout.NewFormLayout(),
		product_title, product,
		quantity_title, quantity,
		supplier_title, supplier,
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
