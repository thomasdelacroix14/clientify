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

type Commande struct {
	Id          int    `json:"id"`
	Numero      string `json:"numero"`
	Produit     string `json:"produit"`
	Quantite    string `json:"quantite"`
	Prix        string `json:"prix"`
	Nom         string `json:"nom"`
	Adresse     string `json:"adresse"`
	TVA         string `json:"tva"`
	Ville       string `json:"ville"`
	Code_postal string `json:"code_postal"`
	Date        string `json:"date"`
}

func loadTableCommand(commands *[]Commande, table *widget.Table, status *widget.Label) {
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

		fyne.Do(func() {
			*commands = fetched
			table.Refresh()
		})
	}()
}

func Show_list_commands() fyne.CanvasObject {
	title := canvas.NewText("Gestion des commandes", color.White)
	title.TextSize = 24

	content := container.NewStack()
	add := widget.NewButton("Ajouter une commande", func() {
		content.Objects = []fyne.CanvasObject{
			Add_command(),
		}
		content.Refresh()
	})

	head := container.NewHBox(container.NewCenter(title), layout.NewSpacer(), container.NewCenter(add))

	var commandes []Commande
	headers := []string{"N° commande", "Produit", "Quantité", "TVA", "Prix", "Nom commande", "Adresse livraison", "Ville", "Code postal", "Date", "Action"}
	status := widget.NewLabel("")
	table := widget.NewTable(
		func() (int, int) {
			return len(commandes) + 1, len(headers)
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
			command_link := cell.Objects[1].(*widget.Hyperlink)

			label.Hide()
			command_link.Hide()

			if id.Row == 0 {
				label.SetText(headers[id.Col])
				label.Show()
				label.Alignment = fyne.TextAlignCenter
				label.Refresh()
				return
			}

			commande := commandes[id.Row-1]

			if id.Col == 10 {
				command_link.SetText("Voir")
				command_link.Alignment = fyne.TextAlignCenter
				label.Hide()
				command_link.OnTapped = func() {
					content.Objects = []fyne.CanvasObject{Show_info_command(commande)}
					content.Refresh()
				}
				command_link.Show()
				return
			}

			command_link.Hide()
			label.Show()
			switch id.Col {
			case 0:
				label.SetText(commande.Numero)
			case 1:
				label.SetText(commande.Produit)
			case 2:
				label.SetText(commande.Quantite)
			case 3:
				label.SetText(commande.TVA)
			case 4:
				label.SetText(commande.Prix)
			case 5:
				label.SetText(commande.Nom)
			case 6:
				label.SetText(commande.Adresse)
			case 7:
				label.SetText(commande.Ville)
			case 8:
				label.SetText(commande.Code_postal)
			case 9:
				label.SetText(commande.Date)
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
	table.SetColumnWidth(7, 200)
	table.SetColumnWidth(8, 200)
	table.SetColumnWidth(9, 200)
	table.SetColumnWidth(10, 200)

	table.SetRowHeight(0, 44)
	for i := 1; i <= len(commandes); i++ {
		table.SetRowHeight(i, 36)
	}

	loadTableCommand(&commandes, table, status)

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
