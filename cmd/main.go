package main

import (
	"fyne.io/fyne/v2/app"
	"fyne.io/fyne/v2/widget"
)

func main() {
	// TODO: initialize Fyne app, build sidebar + content layout, show window
	a := app.New()
	w := a.NewWindow("Hello")
	w.SetContent(widget.NewLabel("Hello World!"))
	w.ShowAndRun()

}
