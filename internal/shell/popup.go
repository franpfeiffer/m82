package shell

import (
	"slices"
	"sync"

	cefbase "github.com/energye/cef/base"
	"github.com/energye/cef/cef"
	cefTypes "github.com/energye/cef/cef/types"
	"github.com/energye/lcl/api"
	"github.com/energye/lcl/api/imports"
	"github.com/energye/lcl/base"
	"github.com/energye/lcl/lcl"
)

var popupAPI = sync.OnceValue(func() *imports.Imports {
	t := api.NewDefaultImports()
	t.Table = []*imports.Table{imports.NewTable("TChromiumCore_OnBeforePopup", 0)}
	return t
})

func onBeforePopup(c cef.IChromium_150, handle func(url string, d cefTypes.TCefWindowOpenDisposition, gesture bool) bool) {
	wrapped, ok := c.(cef.IRaw)
	if !ok {
		return
	}
	raw, ok := wrapped.Raw().(base.IBase)
	if !ok {
		return
	}
	cb := cefbase.NewCallback("TOnBeforePopup", func(arg func(int) uintptr) {
		url := api.GoStr(arg(4))
		d := cefTypes.TCefWindowOpenDisposition(arg(6))
		*(*bool)(cefbase.GetPtr(arg(14))) = handle(url, d, arg(7) != 0)
	})
	base.SetEvent(raw, 0, popupAPI(), api.MakeEventDataPtr(cb))
}

func (s *Shell) popupWindow(popup cef.ICefBrowserView) {
	w := cef.NewWindowComponent(s.owner)
	s.popups = append(s.popups, w)
	w.SetOnWindowCreated(func(sender lcl.IObject, win cef.ICefWindow) {
		w.SetToFillLayout()
		w.AddChildView(popup)
		w.Show()
		popup.RequestFocus()
	})
	w.SetOnGetInitialBounds(func(sender lcl.IObject, win cef.ICefWindow, r *cef.TCefRect) {
		width, height := min(int32(520), s.width), min(int32(700), s.height)
		*r = cef.TCefRect{X: s.screenX + (s.width-width)/2, Y: s.screenY + (s.height-height)/2, Width: width, Height: height}
	})
	w.SetOnGetLinuxWindowProperties(appID)
	w.SetOnCanResize(func(sender lcl.IObject, win cef.ICefWindow, r *bool) { *r = true })
	w.SetOnCanMinimize(func(sender lcl.IObject, win cef.ICefWindow, r *bool) { *r = true })
	w.SetOnCanClose(func(sender lcl.IObject, win cef.ICefWindow, r *bool) { *r = true })
	w.SetOnWindowDestroyed(func(sender lcl.IObject, win cef.ICefWindow) {
		later(func() { s.popups = slices.DeleteFunc(s.popups, func(x cef.ICEFWindowComponent) bool { return x == w }) })
	})
	w.CreateTopLevelWindow()
}
