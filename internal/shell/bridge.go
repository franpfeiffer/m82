package shell

import (
	"encoding/json"
	"unsafe"

	"github.com/energye/cef/cef"
	cefTypes "github.com/energye/cef/cef/types"
	"github.com/energye/energy/v3/ipc"
	"github.com/energye/lcl/lcl"
)

type message struct {
	Op       string `json:"op"`
	ID       int    `json:"id"`
	Text     string `json:"text"`
	URL      string `json:"url"`
	Engine   string `json:"engine"`
	From     int    `json:"from"`
	To       int    `json:"to"`
	Forward  bool   `json:"forward"`
	Seq      int    `json:"seq"`
	Height   int32  `json:"height"`
	Width    int32  `json:"width"`
	Mode     string `json:"mode"`
	Download uint32 `json:"download"`
	Allow    bool   `json:"allow"`
	User     string `json:"user"`
	Pass     string `json:"pass"`
}

type uiView struct {
	chromium cef.IChromium_150
	view     cef.ICEFBrowserViewComponent_150
	ready    bool
	last     map[string]string
}

const uiOrigin = "https://m82.invalid/"

func (s *Shell) newUIView(name string, handle func(message)) *uiView {
	html := uiOrigin + name
	body := []byte(s.page(name))
	u := &uiView{
		chromium: cef.NewChromium(s.owner),
		view:     cef.NewBrowserViewComponent(s.owner),
	}
	u.chromium.Options().SetBackgroundColor(s.background())
	u.view.SetOnGetBrowserRuntimeStyle(func(sender lcl.IObject, r *cefTypes.TCefRuntimeStyle) {
		*r = cefTypes.CEF_RUNTIME_STYLE_ALLOY
	})
	u.chromium.SetOnPreKeyEvent(s.onPreKey)
	u.chromium.SetOnBeforeBrowse(func(sender lcl.IObject, browser cef.ICefBrowser, frame cef.ICefFrame, request cef.ICefRequest, gesture, redirect bool, cancel *bool) {
		*cancel = request.GetUrl() != html
	})
	u.chromium.SetOnGetResourceHandler(func(sender lcl.IObject, browser cef.ICefBrowser, frame cef.ICefFrame, request cef.ICefRequest, h *cef.IEngResourceHandler) {
		if request.GetUrl() == html {
			*h = serve(browser, frame, request, body)
		}
	})
	u.chromium.SetOnDragEnter(func(sender lcl.IObject, browser cef.ICefBrowser, data cef.ICefDragData, mask cefTypes.TCefDragOperations, cancel *bool) {
		*cancel = data.IsLink() || data.IsFile()
	})
	u.chromium.SetOnProcessMessageReceived(func(sender lcl.IObject, browser cef.ICefBrowser, frame cef.ICefFrame, src cefTypes.TCefProcessId, msg cef.ICefProcessMessage, handled *bool) {
		if frame == nil || !frame.IsMain() || frame.GetUrl() != html || !u.owns(browser) {
			return
		}
		m, ok := decode(msg)
		if !ok {
			return
		}
		*handled = true
		if m.Op == "ready" {
			u.ready = true
			u.last = nil
		}
		later(func() { handle(m) })
	})
	if s.uiCtx == nil {
		s.uiCtx = cef.RequestContextRef.NewWithStrX3BoolX2RCHandler("", "", "", false, false, nil)
	}
	u.chromium.CreateBrowserWithStrBVComponentRContextDValue(html, u.view, s.uiCtx, nil)
	return u
}

func serve(browser cef.ICefBrowser, frame cef.ICefFrame, request cef.ICefRequest, body []byte) cef.IEngResourceHandler {
	var h cef.IEngResourceHandler
	for h == nil || h.AsIntfResourceHandler() == 0 {
		h = cef.NewEngResourceHandler(browser, frame, "https", request)
	}
	off := 0
	read := func(out uintptr, size int32, n *int32) bool {
		c := copy(unsafe.Slice((*byte)(unsafe.Add(nil, out)), int(size)), body[off:])
		off += c
		*n = int32(c)
		return c > 0
	}
	h.SetOnResourceProcessRequest(func(request cef.ICefRequest, callback cef.ICefCallback) bool {
		callback.Cont()
		return true
	})
	h.SetOnResourceGetResponseHeaders(func(response cef.ICefResponse, length *int64, redirect *string) {
		response.SetStatus(200)
		response.SetStatusText("OK")
		response.SetMimeType("text/html")
		response.SetCharset("utf-8")
		*length = int64(len(body))
	})
	h.SetOnResourceReadResponse(func(out uintptr, size int32, n *int32, callback cef.ICefCallback) bool {
		return read(out, size, n)
	})
	h.SetOnResourceRead(func(out uintptr, size int32, n *int32, callback cef.ICefResourceReadCallback) bool {
		return read(out, size, n)
	})
	return cef.AsEngResourceHandler(h.AsIntfResourceHandler())
}

func decode(msg cef.ICefProcessMessage) (message, bool) {
	var m message
	if msg.GetName() != "postMessage" {
		return m, false
	}
	args := msg.GetArgumentList()
	bin := args.GetBinary(0)
	if bin == nil || !bin.IsValid() || bin.GetSize() == 0 {
		return m, false
	}
	raw := make([]byte, int(bin.GetSize()))
	bin.GetData(uintptr(unsafe.Pointer(&raw[0])), bin.GetSize(), 0)
	var pm ipc.ProcessMessage
	if json.Unmarshal(raw, &pm) != nil || pm.Type != ipc.MT_EVENT_JS_EMIT || pm.Name != "cmd" {
		return m, false
	}
	args0, ok := pm.Data.([]any)
	if !ok || len(args0) == 0 {
		return m, false
	}
	b, err := json.Marshal(args0[0])
	if err != nil || json.Unmarshal(b, &m) != nil {
		return m, false
	}
	return m, true
}

func (u *uiView) emit(name string, data any) {
	if u == nil || !u.ready {
		return
	}
	payload, err := (&ipc.ProcessMessage{Type: ipc.MT_EVENT_GO_EMIT, Name: name, Data: []any{data}}).ToJSON()
	if err != nil {
		return
	}
	u.send(payload)
}

func (u *uiView) emitState(name string, data any) {
	if u == nil || !u.ready {
		return
	}
	payload, err := (&ipc.ProcessMessage{Type: ipc.MT_EVENT_GO_EMIT, Name: name, Data: []any{data}}).ToJSON()
	if err != nil || u.last[name] == string(payload) {
		return
	}
	if u.last == nil {
		u.last = map[string]string{}
	}
	u.last[name] = string(payload)
	u.send(payload)
}

func (u *uiView) send(payload []byte) {
	browser := u.chromium.Browser()
	if browser == nil || !browser.IsValid() {
		return
	}
	pm := cef.ProcessMessageRef.New("postMessage")
	args := pm.GetArgumentList()
	bin := cef.BinaryValueRef.New(uintptr(unsafe.Pointer(&payload[0])), uint32(len(payload)))
	args.SetBinary(0, bin)
	u.chromium.SendProcessMessageWithPIdPMessageFrame(cefTypes.PID_RENDERER, pm, browser.GetMainFrame())
	bin.Release()
	args.Release()
	pm.Release()
}

func (u *uiView) owns(browser cef.ICefBrowser) bool {
	return owns(u.chromium, browser)
}

func owns(c cef.IChromium_150, browser cef.ICefBrowser) bool {
	b := c.Browser()
	return b != nil && browser != nil && b.IsValid() && b.GetIdentifier() == browser.GetIdentifier()
}

func (u *uiView) focus() {
	u.view.RequestFocus()
	u.chromium.SetFocus(true)
}

func post(fn func(), delay int64) {
	task := cef.NewEngTask()
	task.SetOnTaskExecute(fn)
	task = cef.AsEngTask(task.AsIntfTask())
	cef.MiscFunc.CefPostDelayedTask(cefTypes.TID_UI, task, delay)
	task.Release()
}
