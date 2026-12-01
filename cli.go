//go:build (!windows || cli) && !fyne

package main
import("fmt";"os")
func main(){if len(os.Args)<2||os.Args[1]=="--help"||os.Args[1]=="-h"{fmt.Println("GeoFlip | KML <-> KMZ\nUsage: geoflip FILE [FILE ...]\nConverted files appear alongside originals.");return};failed:=false;for _,p:=range os.Args[1:]{r,e:=convert(p);if e!=nil{fmt.Fprintln(os.Stderr,p,e);failed=true}else{fmt.Println("Created:",r)}};if failed{os.Exit(1)}}
