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

type Fournisseur struct {
	Id       int    `json:"id"`
	Nom      string `json:"nom"`
	Numero   string `json:"numero"`
	Email    string `json:"email"`
	Produit  string `json:"produit"`
	Quantite string `json:"quantite"`
	Prix     string `json:"prix"`
}

func loadTableFournisseur(fournisseurs *[]Fournisseur, table *widget.Table, status *widget.Label) {
	go func() {
		resp, err := http.Get("http://localhost:5000/api/fournisseur/get")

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

		var fetched []Fournisseur
		err = json.Unmarshal(body, &fetched)
		if err != nil {
			fyne.Do(func() {
				status.SetText("Erreur JSON : " + err.Error())
			})
			return
		}

		fyne.Do(func() {
			*fournisseurs = fetched
			table.Refresh()
		})
	}()
}

func Show_list_fournisseurs() fyne.CanvasObject {
	title := canvas.NewText("Gestion des fournisseurs", color.White)
	title.TextSize = 24

	content := container.NewStack()
	add := widget.NewButton("Ajouter un fournisseur", func() {
		content.Objects = []fyne.CanvasObject{
			Add_supplier(),
		}
		content.Refresh()
	})

	head := container.NewHBox(container.NewCenter(title), layout.NewSpacer(), container.NewCenter(add))

	var fournisseurs []Fournisseur
	headers := []string{"Nom", "N° téléphone", "E-mail", "Produit vendu", "Quantité", "Prix / unité", "Action"}
	status := widget.NewLabel("")
	table := widget.NewTable(
		func() (int, int) {
			return len(fournisseurs) + 1, len(headers)
		},
		func() fyne.CanvasObject {
			label := widget.NewLabel("")
			link := widget.NewHyperlink("Voir", nil)
			link.Hide()

			return container.NewStack(label, link)
		},
		func(id widget.TableCellID, obj fyne.CanvasObject) {
			cell := obj.(*fyne.Container)
			label := cell.Objects[0].(*widget.Label)
			fournisseur_link := cell.Objects[1].(*widget.Hyperlink)

			label.Hide()
			fournisseur_link.Hide()

			if id.Row == 0 {
				label.SetText(headers[id.Col])
				label.Show()
				label.Alignment = fyne.TextAlignCenter
				label.Refresh()
				return
			}

			fournisseur := fournisseurs[id.Row-1]

			if id.Col == 6 {
				fournisseur_link.SetText("Voir")
				fournisseur_link.Alignment = fyne.TextAlignCenter
				label.Hide()
				fournisseur_link.OnTapped = func() {
					content.Objects = []fyne.CanvasObject{Show_info_supplier(fournisseur)}
					content.Refresh()
				}
				fournisseur_link.Show()
				return
			}

			fournisseur_link.Hide()
			label.Show()
			switch id.Col {
			case 0:
				label.SetText(fournisseur.Nom)
			case 1:
				label.SetText(fournisseur.Numero)
			case 2:
				label.SetText(fournisseur.Email)
			case 3:
				label.SetText(fournisseur.Produit)
			case 4:
				label.SetText(fournisseur.Quantite)
			case 5:
				label.SetText(fournisseur.Prix)
			}
			label.Alignment = fyne.TextAlignCenter
			label.Refresh()
		},
	)

	table.SetColumnWidth(0, 200)
	table.SetColumnWidth(1, 200)
	table.SetColumnWidth(2, 200)
	table.SetColumnWidth(3, 200)
	table.SetColumnWidth(4, 200)
	table.SetColumnWidth(5, 200)
	table.SetColumnWidth(6, 200)

	table.SetRowHeight(0, 44)
	for i := 1; i <= len(fournisseurs); i++ {
		table.SetRowHeight(i, 36)
	}

	loadTableFournisseur(&fournisseurs, table, status)

	border := canvas.NewRectangle(color.Transparent)
	border.StrokeColor = color.NRGBA{R: 0, G: 0, B: 0, A: 255}
	border.StrokeWidth = 1
	new_table := container.NewStack(border, container.NewPadded(table))

	header := container.NewPadded(head)

	table_area := container.NewPadded(new_table)

	form := container.NewBorder(header, nil, nil, nil, table_area)

	page := container.New(layout.NewCustomPaddedLayout(100, 100, 75, 75), form)
	content.Objects = []fyne.CanvasObject{page}
	content.Refresh()

	return content

}
