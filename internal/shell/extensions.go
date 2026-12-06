package shell

import (
	"encoding/base64"
	"encoding/json"
	"mime"
	"os"
	"path/filepath"
	"reflect"
	"sort"
	"strconv"
	"strings"

	"github.com/energye/cef/cef"
	cefTypes "github.com/energye/cef/cef/types"
	"github.com/energye/lcl/lcl"
)

const measureJS = `(() => {
	if (!window.ipc || window.__m82size) return;
	window.__m82size = true;
	const report = () => {
		const b = document.body;
		if (!b) return;
		const cs = getComputedStyle(b);
		const width = Math.ceil(b.getBoundingClientRect().width + parseFloat(cs.marginLeft) + parseFloat(cs.marginRight));
		const height = Math.ceil(Math.max(b.scrollHeight, b.getBoundingClientRect().height) + parseFloat(cs.marginTop) + parseFloat(cs.marginBottom));
		window.ipc.emit("cmd", [{ op: "extSize", width, height }]);
	};
	new ResizeObserver(report).observe(document.body);
	report();
})()`

type extension struct {
	ID    string `json:"id"`
	Name  string `json:"name"`
	Icon  string `json:"icon"`
	Popup string `json:"popup"`
}

type extPopup struct {
	chromium cef.IChromium_150
	view     cef.ICEFBrowserViewComponent_150
	overlay  cef.ICefOverlayController
	open     string
	size     cef.TCefSize
}

func profileDir(root string) string {
	return filepath.Join(root, "Default")
}

func scanExtensions(root string) []extension {
	dir := profileDir(root)
	settings := map[string]json.RawMessage{}
	for _, name := range []string{"Preferences", "Secure Preferences"} {
		var prefs struct {
			Extensions struct {
				Settings map[string]json.RawMessage `json:"settings"`
			} `json:"extensions"`
		}
		if b, err := os.ReadFile(filepath.Join(dir, name)); err == nil && json.Unmarshal(b, &prefs) == nil {
			for id, raw := range prefs.Extensions.Settings {
				settings[id] = raw
			}
		}
	}
	var out []extension
	for id, raw := range settings {
		var st struct {
			Location       int              `json:"location"`
			Path           string           `json:"path"`
			State          *int             `json:"state"`
			DisableReasons json.RawMessage  `json:"disable_reasons"`
			Manifest       *json.RawMessage `json:"manifest"`
		}
		if json.Unmarshal(raw, &st) != nil || st.Path == "" || st.Location == 5 || st.Location == 10 {
			continue
		}
		if st.State != nil && *st.State == 0 || disabled(st.DisableReasons) {
			continue
		}
		path := st.Path
		if !filepath.IsAbs(path) {
			path = filepath.Join(dir, "Extensions", path)
		}
		if e, ok := readExtension(id, path); ok {
			out = append(out, e)
		}
	}
	sort.Slice(out, func(i, j int) bool { return strings.ToLower(out[i].Name) < strings.ToLower(out[j].Name) })
	return out
}

func disabled(raw json.RawMessage) bool {
	var list []any
	if json.Unmarshal(raw, &list) == nil {
		return len(list) > 0
	}
	var n int
	return json.Unmarshal(raw, &n) == nil && n != 0
}

func readExtension(id, dir string) (extension, bool) {
	var m struct {
		Name          string            `json:"name"`
		DefaultLocale string            `json:"default_locale"`
		Theme         json.RawMessage   `json:"theme"`
		Icons         map[string]string `json:"icons"`
		Action        *actionManifest   `json:"action"`
		BrowserAction *actionManifest   `json:"browser_action"`
		PageAction    *actionManifest   `json:"page_action"`
	}
	b, err := os.ReadFile(filepath.Join(dir, "manifest.json"))
	if err != nil || json.Unmarshal(b, &m) != nil || m.Theme != nil {
		return extension{}, false
	}
	action := m.Action
	if action == nil {
		action = m.BrowserAction
	}
	if action == nil {
		action = m.PageAction
	}
	e := extension{ID: id, Name: localize(dir, m.DefaultLocale, m.Name)}
	icons := m.Icons
	if action != nil {
		e.Popup = strings.TrimPrefix(action.Popup, "/")
		if p := action.icons(); len(p) > 0 {
			icons = p
		}
	}
	e.Icon = iconData(dir, icons)
	return e, e.Name != ""
}

type actionManifest struct {
	Popup string          `json:"default_popup"`
	Icon  json.RawMessage `json:"default_icon"`
}

func (a *actionManifest) icons() map[string]string {
	var one string
	if json.Unmarshal(a.Icon, &one) == nil && one != "" {
		return map[string]string{"32": one}
	}
	var many map[string]string
	_ = json.Unmarshal(a.Icon, &many)
	return many
}

func localize(dir, locale, s string) string {
	if !strings.HasPrefix(s, "__MSG_") || !strings.HasSuffix(s, "__") {
		return s
	}
	key := strings.ToLower(strings.TrimSuffix(strings.TrimPrefix(s, "__MSG_"), "__"))
	for _, loc := range []string{"en", "en_US", locale} {
		b, err := os.ReadFile(filepath.Join(dir, "_locales", loc, "messages.json"))
		if err != nil {
			continue
		}
		var msgs map[string]struct {
			Message string `json:"message"`
		}
		if json.Unmarshal(b, &msgs) != nil {
			continue
		}
		for k, v := range msgs {
			if strings.ToLower(k) == key && v.Message != "" {
				return v.Message
			}
		}
	}
	return ""
}

func iconData(dir string, icons map[string]string) string {
	best, bestSize := "", 0
	for size, file := range icons {
		n, _ := strconv.Atoi(size)
		if best == "" || bestSize < 32 && n > bestSize || n >= 32 && n < bestSize {
			best, bestSize = file, n
		}
	}
	if best == "" {
		return ""
	}
	b, err := os.ReadFile(filepath.Join(dir, strings.TrimPrefix(best, "/")))
	if err != nil || len(b) > 256<<10 {
		return ""
	}
	kind := mime.TypeByExtension(filepath.Ext(best))
	if kind == "" {
		kind = "image/png"
	}
	return "data:" + kind + ";base64," + base64.StdEncoding.EncodeToString(b)
}

func (s *Shell) refreshExtensions() {
	list := scanExtensions(s.store.Dir)
	if reflect.DeepEqual(list, s.exts) && s.extsSent {
		return
	}
	s.exts, s.extsSent = list, true
	s.side.emit("extensions", list)
}

func (s *Shell) openExtension(id string) {
	var e *extension
	for i := range s.exts {
		if s.exts[i].ID == id {
			e = &s.exts[i]
		}
	}
	if e == nil {
		return
	}
	if e.Popup == "" {
		s.open("chrome://extensions/?id="+id, true)
		return
	}
	p := s.extPopup()
	if p.open == id && p.overlay.IsVisible() {
		s.closeExtension()
		return
	}
	p.open = id
	p.size = cef.TCefSize{Width: 360, Height: 240}
	p.chromium.LoadURLWithStrFrame("chrome-extension://"+id+"/"+e.Popup, p.chromium.Browser().GetMainFrame())
	s.placeExtension()
	show(p.overlay, true)
	later(func() {
		if !s.mayFocus() {
			return
		}
		size := p.overlay.GetSize()
		keyChild(size.Width, size.Height)
		p.view.RequestFocus()
		p.chromium.SetFocus(true)
	})
}

func (s *Shell) extPopup() *extPopup {
	if s.ext != nil {
		return s.ext
	}
	p := &extPopup{chromium: cef.NewChromium(s.owner), view: cef.NewBrowserViewComponent(s.owner)}
	p.view.SetOnGetBrowserRuntimeStyle(func(sender lcl.IObject, r *cefTypes.TCefRuntimeStyle) {
		*r = cefTypes.CEF_RUNTIME_STYLE_ALLOY
	})
	p.chromium.SetOnPreKeyEvent(s.onPreKey)
	p.chromium.SetOnLoadEnd(func(sender lcl.IObject, browser cef.ICefBrowser, frame cef.ICefFrame, status int32) {
		if frame.IsMain() && strings.HasPrefix(frame.GetUrl(), "chrome-extension://") {
			frame.ExecuteJavaScript(measureJS, frame.GetUrl(), 0)
		}
	})
	p.chromium.SetOnProcessMessageReceived(func(sender lcl.IObject, browser cef.ICefBrowser, frame cef.ICefFrame, src cefTypes.TCefProcessId, msg cef.ICefProcessMessage, handled *bool) {
		m, ok := decode(msg)
		if !ok || m.Op != "extSize" {
			return
		}
		*handled = true
		later(func() {
			p.size = cef.TCefSize{Width: min(max(m.Width, 25), 800), Height: min(max(m.Height, 25), 600)}
			s.placeExtension()
		})
	})
	route := func(url string, d cefTypes.TCefWindowOpenDisposition, gesture bool) bool {
		later(func() {
			s.closeExtension()
			s.open(url, true)
		})
		return true
	}
	p.chromium.SetOnOpenUrlFromTab(func(sender lcl.IObject, browser cef.ICefBrowser, frame cef.ICefFrame, url string, d cefTypes.TCefWindowOpenDisposition, gesture bool, result *bool) {
		*result = route(url, d, gesture)
	})
	onBeforePopup(p.chromium, route)
	p.chromium.CreateBrowserWithStrBVComponentRContextDValue("about:blank", p.view, nil, nil)
	p.overlay = s.win.AddOverlayView(p.view.BrowserView(), cefTypes.CEF_DOCKING_MODE_CUSTOM, true)
	show(p.overlay, false)
	s.ext = p
	return p
}

func (s *Shell) placeExtension() {
	p := s.ext
	if p == nil || p.open == "" {
		return
	}
	w := max(p.size.Width, 40)
	h := max(p.size.Height, 30)
	x := s.width - w - gap
	if !s.settings.SidebarCollapsed || s.peeking {
		x = s.width - s.settings.SidebarWidth - w
	}
	y := max(s.height-h-48, int32(gap))
	p.overlay.SetBounds(cef.TCefRect{X: max(x, gap), Y: y, Width: w, Height: h})
}

func (s *Shell) closeExtension() {
	if s.ext == nil || !s.ext.overlay.IsVisible() {
		return
	}
	show(s.ext.overlay, false)
	s.ext.open = ""
	s.ext.chromium.LoadURLWithStrFrame("about:blank", s.ext.chromium.Browser().GetMainFrame())
	keyMain()
}

func (s *Shell) ownsExtension(browser cef.ICefBrowser) bool {
	return s.ext != nil && owns(s.ext.chromium, browser)
}
