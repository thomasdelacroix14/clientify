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

func Add_command() fyne.CanvasObject {
	add_command_title := canvas.NewText("Ajouter une commande", color.White)
	add_command_title.TextSize = 22

	numero_title := canvas.NewText("N° commande :", color.White)
	numero_title.TextSize = 20
	numero := widget.NewEntry()
	numero.SetPlaceHolder("06487562")

	produit_title := canvas.NewText("Produit :", color.White)
	produit_title.TextSize = 20
	produit := widget.NewEntry()
	produit.SetPlaceHolder("")

	quantite_title := canvas.NewText("Quantité :", color.White)
	quantite_title.TextSize = 20
	quantite := widget.NewEntry()
	quantite.SetPlaceHolder("")

	tva_title := canvas.NewText("TVA :", color.White)
	tva_title.TextSize = 20
	tva := widget.NewEntry()
	tva.SetPlaceHolder("5.5")

	prix_title := canvas.NewText("Prix :", color.White)
	prix_title.TextSize = 20
	prix := widget.NewEntry()
	prix.SetPlaceHolder("")

	nom_title := canvas.NewText("Nom :", color.White)
	nom_title.TextSize = 20
	nom := widget.NewEntry()
	nom.SetPlaceHolder("")

	adresse_title := canvas.NewText("Adresse livraison :", color.White)
	adresse_title.TextSize = 20
	adresse := widget.NewEntry()
	adresse.SetPlaceHolder("")

	ville_title := canvas.NewText("Ville :", color.White)
	ville_title.TextSize = 20
	ville := widget.NewEntry()
	ville.SetPlaceHolder("")

	cp_title := canvas.NewText("Code postal :", color.White)
	adresse_title.TextSize = 20
	cp := widget.NewEntry()
	cp.SetPlaceHolder("")

	date_title := canvas.NewText("Date :", color.White)
	date_title.TextSize = 20
	date := widget.NewEntry()
	date.SetPlaceHolder("01-01-2026")

	content := container.NewStack()
	back := widget.NewButton("Retour", func() {
		fyne.Do(func() {
			view := Show_list_commands()
			content.Objects = []fyne.CanvasObject{view}
			content.Refresh()
		})
	})

	title := container.NewHBox(add_command_title, layout.NewSpacer(), back)

	add_button := widget.NewButton("Ajouter une commande", func() {
		commande := map[string]string{
			"numero":      numero.Text,
			"produit":     produit.Text,
			"quantite":    quantite.Text,
			"tva":         tva.Text,
			"prix":        prix.Text,
			"nom":         nom.Text,
			"adresse":     adresse.Text,
			"ville":       ville.Text,
			"code_postal": cp.Text,
			"date":        date.Text,
		}

		jsonData, _ := json.Marshal(commande)
		resp, err := http.Post(
			"http://localhost:5000/api/commande/create",
			"application/json",
			bytes.NewBuffer(jsonData),
		)
		if err != nil {
			return
		}

		defer resp.Body.Close()

		if resp.StatusCode >= 200 && resp.StatusCode < 300 {
			fyne.Do(func() {
				view := Show_list_commands()
				content.Objects = []fyne.CanvasObject{view}
				content.Refresh()
			})
		} else {
			dialog.ShowInformation("Ajout commande", "Erreur lors de la création de la commande.", nil)
		}
	})

	grid := container.New(layout.NewFormLayout(),
		numero_title, numero,
		produit_title, produit,
		quantite_title, quantite,
		tva_title, tva,
		prix_title, prix,
		nom_title, nom,
		adresse_title, adresse,
		ville_title, ville,
		cp_title, cp,
		date_title, date,
	)

	form := container.NewVBox(
		title,
		grid,
		add_button,
	)

	tab := container.New(layout.NewCustomPaddedLayout(100, 100, 300, 300), form)
	content.Objects = []fyne.CanvasObject{tab}
	content.Refresh()

	return content
}
