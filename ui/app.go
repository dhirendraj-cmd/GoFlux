package ui

import (
	"fmt"
	"path/filepath"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/app"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/widget"
	"github.com/dhirendraj-cmd/multiFiles-copying-project/internal"
	"github.com/wierdling/gofiledialog"
)


func copyFilesFunc(srcFolder string, destFolder string, filesToCopy []string, fluxWindow fyne.Window) (int, error) {
		if destFolder == "" {
			dialog.ShowError(fmt.Errorf("no destination selected"), fluxWindow)
			return 1, fmt.Errorf("no destination selected")
		}

		// Your copy logic here — this READS destFolder
		fmt.Println("Copying to:", destFolder)

		cnt, err := internal.CopyFunc(srcFolder, destFolder, filesToCopy)
		if err!=nil{
			dialog.ShowError(fmt.Errorf("Error while copying files %w", err), fluxWindow)
			return 1, fmt.Errorf("Error while copying files %w", err)
		}

		if cnt==0{
			dialog.ShowInformation("Success", fmt.Sprintf("Copied %d file(s) to %s", cnt, destFolder), fluxWindow)
		} else if cnt>0{
			dialog.ShowInformation("Success", fmt.Sprintf("Copied %d file(s) to %s", cnt, destFolder), fluxWindow)
		}

		return 0, nil
	}



func Run(){
	
	var filesToCopy []string
	var srcFolder string
	var destFolder string

	fluxApp := app.NewWithID("com.dhirendra.goflux")
	fluxWindow := fluxApp.NewWindow("GoFlux")

	label := widget.NewLabel("No Files Selected")


	// selecting files from source
	srcBrowserBtn := widget.NewButton("Select Files", func ()  {
		gofiledialog.ShowOpen(func (selectedFilesList []string, err error)  {
			if err!=nil{
				dialog.ShowError(err, fluxWindow)
				return
			}

			if len(selectedFilesList) == 0{
				label.SetText("Cancelled")
				return
			}


			label.SetText(fmt.Sprintf("Selected %d files(s)", len(selectedFilesList)))

			for _, i := range selectedFilesList{
				filesToCopy = append(filesToCopy, filepath.Base(i))
			}

			srcFolder = filepath.Dir(selectedFilesList[0])

		}, fluxWindow,
			gofiledialog.WithTitle("Choose Files "),
			gofiledialog.WithMultiSelect(true),
			gofiledialog.WithFilters(
				gofiledialog.Filter{Name: "All Files"},
			),
		)
	})


	// selecting destination folder
	destSelectBtn := widget.NewButton("Select Destination", func ()  {
		gofiledialog.ShowFolder(func(paths []string, err error) {
			if err!=nil{
				dialog.ShowError(err, fluxWindow)
				return
			}

			if len(paths) == 0 {
				return
			}

			destFolder = paths[0]

		}, fluxWindow,
			gofiledialog.WithTitle("Select Destination Folder"),
	)
		
	})


	// calling copy function
	copyBtn := widget.NewButton("Copy", func ()  {
		nos, err := copyFilesFunc(srcFolder, destFolder, filesToCopy, fluxWindow)
		if err != nil && nos==1 {
			dialog.ShowError(err, fluxWindow)
			return
		}
	})

	grid := container.NewGridWrap(fyne.NewSize(250, 100), srcBrowserBtn, destSelectBtn, copyBtn)


	fluxWindow.SetContent(grid)
	fluxWindow.Resize(fyne.NewSize(300, 300))
	fluxWindow.ShowAndRun()
	
}
