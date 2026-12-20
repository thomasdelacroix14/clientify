package view

import (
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

func load_infos_commande(status *widget.Label) {
	go func() {
		resp, err := http.Get("http://localhost:5000/api/commande/get")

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

		var fetched []Commande
		err = json.Unmarshal(body, &fetched)
		if err != nil {
			fyne.Do(func() {
				status.SetText("Erreur JSON : " + err.Error())
			})
			return
		}
	}()
}

func Show_info_command(commande Commande) fyne.CanvasObject {
	status := widget.NewLabel("")

	load_infos_commande(status)

	view_command_title := canvas.NewText("Informations commande", color.White)
	view_command_title.TextSize = 22

	numero_title := canvas.NewText("N° commande : ", color.White)
	numero_title.TextSize = 20
	numero := widget.NewEntry()
	numero.SetText(commande.Numero)

	produit_title := canvas.NewText("Produit : ", color.White)
	produit_title.TextSize = 20
	produit := widget.NewEntry()
	produit.SetText(commande.Produit)

	quantite_title := canvas.NewText("Quantité : ", color.White)
	quantite_title.TextSize = 20
	quantite := widget.NewEntry()
	quantite.SetText(commande.Quantite)

	tva_title := canvas.NewText("TVA : ", color.White)
	tva_title.TextSize = 20
	tva := widget.NewEntry()
	tva.SetText(commande.TVA)

	prix_title := canvas.NewText("Prix : ", color.White)
	prix_title.TextSize = 20
	prix := widget.NewEntry()
	prix.SetText(commande.Prix)

	nom_title := canvas.NewText("Nom : ", color.White)
	nom_title.TextSize = 20
	nom := widget.NewEntry()
	nom.SetText(commande.Nom)

	adresse_title := canvas.NewText("Adresse livraison : ", color.White)
	adresse_title.TextSize = 20
	adresse := widget.NewEntry()
	adresse.SetText(commande.Adresse)

	ville_title := canvas.NewText("Ville : ", color.White)
	ville_title.TextSize = 20
	ville := widget.NewEntry()
	ville.SetText(commande.Ville)

	cp_title := canvas.NewText("Code postal : ", color.White)
	cp_title.TextSize = 20
	cp := widget.NewEntry()
	cp.SetText(commande.Code_postal)

	date_title := canvas.NewText("Date : ", color.White)
	date_title.TextSize = 20
	date := widget.NewEntry()
	date.SetText(commande.Date)

	content := container.NewStack()
	back := widget.NewButton("Retour", func() {
		fyne.Do(func() {
			view := Show_list_commands()
			content.Objects = []fyne.CanvasObject{view}
			content.Refresh()
		})
	})

	title := container.NewHBox(view_command_title, layout.NewSpacer(), back)

	export_btn := widget.NewButton("Exporter en PDF", func() {

	})

	delete_btn := widget.NewButton("Supprimer", func() {
		url := fmt.Sprintf("http://localhost:5000/api/commande/delete/%d", commande.Id)
		req, err := http.NewRequest(http.MethodDelete, url, nil)

		if err != nil {
			return
		}

		req.Header.Set("Content-Type", "application/json")
		resp, err := http.DefaultClient.Do(req)

		if resp.StatusCode >= 200 && resp.StatusCode < 300 {
			fyne.Do(func() {
				view := Show_list_commands()
				content.Objects = []fyne.CanvasObject{view}
				content.Refresh()
			})
		} else {
			dialog.ShowInformation("Suppression commande", "Erreur lors de la suppression de la commande.", nil)
		}

		defer resp.Body.Close()
	})

	buttons := container.NewHBox(export_btn, layout.NewSpacer(), delete_btn)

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
		buttons,
	)

	tab := container.New(layout.NewCustomPaddedLayout(100, 100, 300, 300), form)
	content.Objects = []fyne.CanvasObject{tab}

	return content
}
