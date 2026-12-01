//go:build fyne

package main

import (
 "fmt"
 "os"
 "strings"
 "fyne.io/fyne/v2"
 "fyne.io/fyne/v2/app"
 "fyne.io/fyne/v2/container"
 "fyne.io/fyne/v2/dialog"
 "fyne.io/fyne/v2/storage"
 "fyne.io/fyne/v2/widget"
)
func main(){
 a:=app.NewWithID("com.johnnyvontruant.geoflip")
 w:=a.NewWindow("GeoFlip | KML ↔ KMZ")
 w.Resize(fyne.NewSize(650,420))
 title:=widget.NewLabelWithStyle("GeoFlip",fyne.TextAlignCenter,fyne.TextStyle{Bold:true})
 subtitle:=widget.NewLabelWithStyle("DROP. CONVERT. GO.",fyne.TextAlignCenter,fyne.TextStyle{})
 hint:=widget.NewLabelWithStyle("Drop KML or KMZ files anywhere in this window.",fyne.TextAlignCenter,fyne.TextStyle{})
 status:=widget.NewLabel("Ready. Originals are never overwritten.")
 log:=widget.NewLabel("No conversions yet.")
 log.Wrapping=fyne.TextWrapWord
 var history []string
 busy:=false
 var browse *widget.Button
 run:=func(paths []string){
  if busy||len(paths)==0{return}
  busy=true;browse.Disable();status.SetText("Converting…")
  go func(){
   var lines []string
   for _,p:=range paths{r,e:=convert(p);if e!=nil{lines=append(lines,fmt.Sprintf("ERROR: %s\n%s",p,e))}else{lines=append(lines,"Created: "+r)}}
   fyne.Do(func(){history=append(lines,history...);log.SetText(strings.Join(history,"\n\n"));status.SetText("Finished. Review results below.");busy=false;browse.Enable()})
  }()
 }
 browse=widget.NewButton("Browse for a file",func(){
  d:=dialog.NewFileOpen(func(r fyne.URIReadCloser,e error){if e!=nil{dialog.ShowError(e,w);return};if r==nil{return};uri:=r.URI();r.Close();if uri.Scheme()=="file"{run([]string{uri.Path()})}},w)
  d.SetFilter(storage.NewExtensionFileFilter([]string{".kml",".kmz",".KML",".KMZ"}));d.Show()
 })
 w.SetOnDropped(func(_ fyne.Position,uris []fyne.URI){var paths []string;for _,u:=range uris{if u.Scheme()=="file"{paths=append(paths,u.Path())}};run(paths)})
 w.SetContent(container.NewBorder(container.NewVBox(title,subtitle,widget.NewSeparator(),hint,browse,widget.NewSeparator(),status),widget.NewLabel("Offline • Output beside original • Review geographic data before use"),nil,nil,container.NewVScroll(log)))
 if len(os.Args)>1{run(os.Args[1:])}
 w.ShowAndRun()
}
