package view

import (
	"image/color"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/layout"
	"fyne.io/fyne/v2/widget"
)

func Show_info_supplier(fournisseur Fournisseur) fyne.CanvasObject {
	view_supplier_title := canvas.NewText("Informations fournisseur", color.White)
	view_supplier_title.TextSize = 22

	lastname_title := canvas.NewText("Nom : ", color.White)
	lastname_title.TextSize = 20
	lastname := widget.NewEntry()
	lastname.SetText(fournisseur.Nom)

	numero_title := canvas.NewText("N° téléphone : ", color.White)
	numero_title.TextSize = 20
	numero := widget.NewEntry()
	numero.SetText(fournisseur.Numero)

	email_title := canvas.NewText("E-mail : ", color.White)
	email_title.TextSize = 20
	email := widget.NewEntry()
	email.SetText(fournisseur.Email)

	product_title := canvas.NewText("Produit vendu : ", color.White)
	product_title.TextSize = 20
	product := widget.NewEntry()
	product.SetText(fournisseur.Produit)

	quantity_title := canvas.NewText("Quantité : ", color.White)
	quantity_title.TextSize = 20
	quantity := widget.NewEntry()
	quantity.SetText(fournisseur.Quantite)

	price_title := canvas.NewText("Prix : ", color.White)
	price_title.TextSize = 20
	price := widget.NewEntry()
	price.SetText(fournisseur.Prix)

	content := container.NewStack()
	back := widget.NewButton("Retour", func() {
		fyne.Do(func() {
			view := Show_list_clients()
			content.Objects = []fyne.CanvasObject{view}
			content.Refresh()
		})
	})

	title := container.NewHBox(view_supplier_title, layout.NewSpacer(), back)

	edit_btn := widget.NewButton("Modifier", func() {})

	delete_btn := widget.NewButton("Supprimer", func() {})

	buttons := container.NewHBox(edit_btn, layout.NewSpacer(), delete_btn)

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
		buttons,
	)

	tab := container.New(layout.NewCustomPaddedLayout(125, 125, 300, 300), form)
	content.Objects = []fyne.CanvasObject{tab}

	return content
}
