package main

import (
	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/app"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/widget"
	"github.com/dustin/go-humanize"
	"higher-lower/database"
	"higher-lower/operations"
	"image/color"
	"strconv"
	"time"
)

func main() {
	database.Connect()
	database.Init()
	defer database.Close()

	firstArtist := database.Select()
	secondArtist := database.Select()
	score := 0

	myApp := app.New()
	myWindow := myApp.NewWindow("Higher - Lower Game")

	scoreBox := widget.NewLabel(strconv.Itoa(score))

	leftName := canvas.NewText(firstArtist.Name, color.White)
	leftName.TextSize = 20
	leftListeners := widget.NewLabel(humanize.Comma(int64(firstArtist.Listeners)))
	leftName.Alignment = fyne.TextAlignCenter
	leftListeners.Alignment = fyne.TextAlignCenter

	leftBox := container.NewVBox(leftName, leftListeners)

	leftPhoto := operations.LoadFromURL(firstArtist.Picture)
	leftPhoto.FillMode = canvas.ImageFillStretch
	leftOverlay := canvas.NewRectangle(&color.NRGBA{R: 0, G: 0, B: 0, A: 150})
	leftPhoto.SetMinSize(fyne.NewSize(300, 400))

	left := container.NewMax(leftPhoto, leftOverlay, container.NewCenter(leftBox))

	rightName := canvas.NewText(secondArtist.Name, color.White)
	rightName.TextSize = 20
	rightName.Alignment = fyne.TextAlignCenter

	var rightPhoto *canvas.Image
	rightPhoto = operations.LoadFromURL(secondArtist.Picture)
	rightPhoto.FillMode = canvas.ImageFillStretch
	overlayRight := canvas.NewRectangle(&color.NRGBA{R: 0, G: 0, B: 0, A: 150})
	rightPhoto.SetMinSize(fyne.NewSize(300, 400))

	rightHigher := widget.NewButton("Higher", func() {
		if !operations.Check4Higher(firstArtist.Listeners, secondArtist.Listeners) {
			time.Sleep(200 * time.Millisecond)
			myApp.Quit()
		}
		time.Sleep(10 * time.Millisecond)
		score++
		scoreBox.SetText(strconv.Itoa(score))
		operations.Update(&firstArtist, &secondArtist)
		leftName.Text = firstArtist.Name
		leftName.Refresh()
		leftListeners.SetText(humanize.Comma(int64(firstArtist.Listeners)))

		newLeft := operations.LoadFromURL(firstArtist.Picture)
		leftPhoto.Resource = newLeft.Resource
		leftPhoto.Refresh()

		newRight := operations.LoadFromURL(secondArtist.Picture)
		rightPhoto.Resource = newRight.Resource
		rightPhoto.Refresh()

		rightName.Text = secondArtist.Name
		rightName.Refresh()
	})

	rightLower := widget.NewButton("Lower", func() {
		if !operations.Check4Lower(firstArtist.Listeners, secondArtist.Listeners) {
			time.Sleep(200 * time.Millisecond)
			myApp.Quit()
		}
		time.Sleep(10 * time.Millisecond)
		score++
		scoreBox.SetText(strconv.Itoa(score))
		operations.Update(&firstArtist, &secondArtist)
		leftName.Text = firstArtist.Name
		leftName.Refresh()
		leftListeners.SetText(humanize.Comma(int64(firstArtist.Listeners)))

		newLeft := operations.LoadFromURL(firstArtist.Picture)
		leftPhoto.Resource = newLeft.Resource
		leftPhoto.Refresh()

		newRight := operations.LoadFromURL(secondArtist.Picture)
		rightPhoto.Resource = newRight.Resource
		rightPhoto.Refresh()

		rightName.Text = secondArtist.Name
		rightName.Refresh()
	})

	rightBox := container.NewVBox(
		rightName,
		rightHigher,
		rightLower,
	)
	right := container.NewMax(rightPhoto, overlayRight, container.NewCenter(rightBox))

	split := container.NewHSplit(left, right)
	split.SetOffset(0.5)

	content := container.NewBorder(
		container.NewHBox(scoreBox),
		nil,
		nil,
		nil,
		split,
	)

	myWindow.SetContent(content)
	myWindow.Resize(fyne.NewSize(600, 400))
	myWindow.ShowAndRun()
}
