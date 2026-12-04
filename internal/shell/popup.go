package shell

import (
	"sync"

	cefbase "github.com/energye/cef/base"
	"github.com/energye/cef/cef"
	cefTypes "github.com/energye/cef/cef/types"
	"github.com/energye/lcl/api"
	"github.com/energye/lcl/api/imports"
	"github.com/energye/lcl/base"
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
