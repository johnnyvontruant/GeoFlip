//go:build windows && !cli && !fyne

package main
import("os";"strings";"syscall";"unsafe";"runtime")
var u=syscall.NewLazyDLL("user32.dll")
var k=syscall.NewLazyDLL("kernel32.dll")
var sh=syscall.NewLazyDLL("shell32.dll")
func call(d *syscall.LazyDLL,n string,a ...uintptr)uintptr{r,_,_:=d.NewProc(n).Call(a...);return r}
func s(t string)uintptr{p,_:=syscall.UTF16PtrFromString(t);return uintptr(unsafe.Pointer(p))}
type wc struct{Size,Style uint32;Proc uintptr;ClsExtra,WndExtra int32;Instance,Icon,Cursor,Background,Menu,Class,SmallIcon uintptr}
type msg struct{H uintptr;M uint32;W,L uintptr;Time uint32;X,Y int32;Private uint32}
var status uintptr
func process(paths []string){var lines []string;for _,p:=range paths{r,e:=convert(p);if e!=nil{lines=append(lines,"ERROR: "+p+"\r\n"+e.Error())}else{lines=append(lines,"Created: "+r)}};call(u,"SetWindowTextW",status,s(strings.Join(lines,"\r\n\r\n")))}
func wnd(h,m,w,l uintptr)uintptr{switch m{case 0x233:count:=call(sh,"DragQueryFileW",w,0xffffffff,0,0);var paths []string;for i:=uintptr(0);i<count;i++{n:=call(sh,"DragQueryFileW",w,i,0,0);b:=make([]uint16,n+1);call(sh,"DragQueryFileW",w,i,uintptr(unsafe.Pointer(&b[0])),n+1);paths=append(paths,syscall.UTF16ToString(b))};call(sh,"DragFinish",w);process(paths);return 0;case 2:call(u,"PostQuitMessage",0);return 0};return call(u,"DefWindowProcW",h,m,w,l)}
func main(){runtime.LockOSThread();instance:=call(k,"GetModuleHandleW",0);class:=s("GeoFlipWindow");c:=wc{Size:uint32(unsafe.Sizeof(wc{})),Proc:syscall.NewCallback(wnd),Instance:instance,Cursor:call(u,"LoadCursorW",0,32512),Background:6,Class:class};call(u,"RegisterClassExW",uintptr(unsafe.Pointer(&c)));h:=call(u,"CreateWindowExW",0,class,s("GeoFlip | KML / KMZ Converter"),0x10CA0000,100,100,650,410,0,0,instance,0);if h==0{call(u,"MessageBoxW",0,s("Unable to open application"),s("GeoFlip"),16);return};font:=call(syscall.NewLazyDLL("gdi32.dll"),"GetStockObject",17);child:=func(kind,t string,style,x,y,ww,hh uintptr)uintptr{r:=call(u,"CreateWindowExW",0,s(kind),s(t),style,x,y,ww,hh,h,0,instance,0);call(u,"SendMessageW",r,0x30,font,1);return r};child("STATIC","G E O F L I P   /   KML <-> KMZ",0x50000000,24,20,590,30);child("STATIC","Drop KML or KMZ files here.\r\nConverted files appear beside originals.",0x50000000,24,60,590,48);status=child("EDIT","Ready. Drop files here to convert.",0x50300844,24,125,590,210);call(sh,"DragAcceptFiles",h,1);if len(os.Args)>1{process(os.Args[1:])};var m msg;for{r:=call(u,"GetMessageW",uintptr(unsafe.Pointer(&m)),0,0,0);if int32(r)<=0{break};call(u,"TranslateMessage",uintptr(unsafe.Pointer(&m)));call(u,"DispatchMessageW",uintptr(unsafe.Pointer(&m)))}}
