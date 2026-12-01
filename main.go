package main

import (
 "archive/zip"
 "encoding/xml"
 "fmt"
 "io"
 "os"
 "path/filepath"
 "strings"
)
const maxKML = 512*1024*1024
func validate(p string) error {
 f,e:=os.Open(p); if e!=nil{return e}; defer f.Close()
 d:=xml.NewDecoder(f); depth,roots:=0,0
 for {
  t,e:=d.Token()
  if e==io.EOF {if roots==1&&depth==0{return nil};return fmt.Errorf("incomplete KML document")}
  if e!=nil{return e}
  switch v:=t.(type){
  case xml.StartElement:
   if depth==0 {roots++;if roots!=1||v.Name.Local!="kml"{return fmt.Errorf("not a single KML document")}}
   depth++
  case xml.EndElement: depth--
  case xml.CharData: if depth==0&&strings.TrimSpace(string(v))!=""{return fmt.Errorf("unexpected text outside KML root")}
  }
 }
}
func output(p,ext string)(*os.File,string,error){
 base:=strings.TrimSuffix(p,filepath.Ext(p))
 for i:=0;;i++{n:=base+ext;if i>0{n=fmt.Sprintf("%s (%d)%s",base,i,ext)};f,e:=os.OpenFile(n,os.O_WRONLY|os.O_CREATE|os.O_EXCL,0666);if os.IsExist(e){continue};return f,n,e}
}
func convert(p string)(result string,err error){
 ext:=strings.ToLower(filepath.Ext(p))
 if ext!=".kml"&&ext!=".kmz"{return "",fmt.Errorf("choose a KML or KMZ file")}
 st,e:=os.Stat(p);if e!=nil{return "",e};if !st.Mode().IsRegular(){return "",fmt.Errorf("not a regular file")}
 var src io.ReadCloser
 var extras int
 if ext==".kml"{
  if st.Size()>maxKML{return "",fmt.Errorf("KML exceeds 512 MiB limit")}
  if err=validate(p);err!=nil{return};src,err=os.Open(p)
 }else{
  z,e:=zip.OpenReader(p);if e!=nil{return "",e};defer z.Close()
  var chosen *zip.File;count,rootCount:=0,0
  for _,f:=range z.File{if f.FileInfo().IsDir(){continue};if strings.EqualFold(filepath.Ext(f.Name),".kml"){count++;if strings.EqualFold(f.Name,"doc.kml"){rootCount++};if chosen==nil||strings.EqualFold(f.Name,"doc.kml"){chosen=f}}else{extras++}}
  if rootCount>1{return "",fmt.Errorf("multiple root doc.kml entries")}
  if chosen==nil{return "",fmt.Errorf("KMZ contains no KML")}
  if count>1&&rootCount==0{return "",fmt.Errorf("multiple KML files without a root doc.kml")}
  extras+=count-1
  if chosen.UncompressedSize64>maxKML{return "",fmt.Errorf("KML exceeds 512 MiB limit")}
  src,err=chosen.Open()
 }
 if err!=nil{return};defer src.Close()
 target:=".kmz";if ext==".kmz"{target=".kml"}
 out,n,e:=output(p,target);if e!=nil{return "",e}
 defer func(){out.Close();if err!=nil{os.Remove(n)}}()
 copyLimited:=func(w io.Writer)error{n,e:=io.Copy(w,io.LimitReader(src,maxKML+1));if e==nil&&n>maxKML{return fmt.Errorf("KML exceeds 512 MiB limit")};return e}
 if ext==".kml"{w:=zip.NewWriter(out);var entry io.Writer;entry,err=w.Create("doc.kml");if err==nil{err=copyLimited(entry)};ce:=w.Close();if err==nil{err=ce}}else{err=copyLimited(out)}
 if ce:=out.Close();err==nil{err=ce};if err!=nil{return}
 if ext==".kmz"{if err=validate(n);err!=nil{return}}
 result=n;if extras>0{result+=fmt.Sprintf(" (warning: %d additional archive file(s) not extracted; linked assets may be missing)",extras)};return
}
