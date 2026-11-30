package ui

import (
	"fmt"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/app"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/widget"
	"github.com/wierdling/gofiledialog"
)




func Run(){
	
	var destFolder string

	fluxApp := app.New()
	fluxWindow := fluxApp.NewWindow("GoFlux")

	label := widget.NewLabel("No Files Selected")

	srcBrowserBtn := widget.NewButton("Select Files", func ()  {
		gofiledialog.ShowOpen(func (paths []string, err error)  {
			if err!=nil{
				dialog.ShowError(err, fluxWindow)
				return
			}

			if len(paths) == 0{
				label.SetText("Cancelled")
				return
			}

			label.SetText(fmt.Sprintf("Selected %d files(s)", len(paths)))
			for _, i := range paths{
				fmt.Println(i)
			}
		}, fluxWindow,
			gofiledialog.WithTitle("Choose Files "),
			gofiledialog.WithMultiSelect(true),
			gofiledialog.WithFilters(
				gofiledialog.Filter{Name: "All Files"},
			),
		)
	})

	destSelectBtn := widget.NewButton("Select Destination", func ()  {
		dialog.ShowFolderOpen(func(uri fyne.ListableURI, err error) {
			if err!=nil{
				dialog.ShowError(err, fluxWindow)
				return
			}

			if uri==nil{
				return
			}

			destFolder = uri.Path()

		}, fluxWindow)
	})

	copyBtn := widget.NewButton("Copy", func() {
		if destFolder == "" {
			dialog.ShowError(fmt.Errorf("no destination selected"), fluxWindow)
			return
		}

		// Your copy logic here — this READS destFolder
		fmt.Println("Copying to:", destFolder)
		// for _, src := range selectedFiles {
		//     copyFile(src, filepath.Join(destFolder, filepath.Base(src)))
		// }
	})

	grid := container.NewGridWrap(fyne.NewSize(150, 50), srcBrowserBtn, destSelectBtn, copyBtn)


	fluxWindow.SetContent(grid)
	fluxWindow.Resize(fyne.NewSize(300, 300))
	fluxWindow.ShowAndRun()
	
}
