package shell

import (
	"net/url"
	"slices"
	"strings"

	"github.com/energye/cef/cef"
	cefTypes "github.com/energye/cef/cef/types"
	"github.com/energye/lcl/lcl"
)

type kind struct {
	bit   uint32
	name  string
	label string
}

var permissionKinds = []kind{
	{cefTypes.CEF_PERMISSION_TYPE_CAMERA_STREAM, "camera", "Use your camera"},
	{cefTypes.CEF_PERMISSION_TYPE_CAMERA_PAN_TILT_ZOOM, "camera", "Move your camera"},
	{cefTypes.CEF_PERMISSION_TYPE_MIC_STREAM, "microphone", "Use your microphone"},
	{cefTypes.CEF_PERMISSION_TYPE_GEOLOCATION, "location", "Know your location"},
	{cefTypes.CEF_PERMISSION_TYPE_NOTIFICATIONS, "notifications", "Show notifications"},
	{cefTypes.CEF_PERMISSION_TYPE_MULTIPLE_DOWNLOADS, "downloads", "Download multiple files"},
	{cefTypes.CEF_PERMISSION_TYPE_CLIPBOARD, "clipboard", "See text and images copied to the clipboard"},
	{cefTypes.CEF_PERMISSION_TYPE_MIDI_SYSEX, "midi", "Use your MIDI devices"},
	{cefTypes.CEF_PERMISSION_TYPE_LOCAL_FONTS, "fonts", "Use the fonts on your computer"},
	{cefTypes.CEF_PERMISSION_TYPE_IDLE_DETECTION, "idle", "Know when you're actively using this device"},
	{cefTypes.CEF_PERMISSION_TYPE_WINDOW_MANAGEMENT, "windows", "Manage windows on all your displays"},
	{cefTypes.CEF_PERMISSION_TYPE_STORAGE_ACCESS, "storage", "Use cookies and site data"},
	{cefTypes.CEF_PERMISSION_TYPE_TOP_LEVEL_STORAGE_ACCESS, "storage", "Use cookies and site data"},
	{cefTypes.CEF_PERMISSION_TYPE_FILE_SYSTEM_ACCESS, "files", "Edit files on your device"},
	{cefTypes.CEF_PERMISSION_TYPE_KEYBOARD_LOCK, "keyboard", "Use your keyboard"},
	{cefTypes.CEF_PERMISSION_TYPE_POINTER_LOCK, "pointer", "Use your mouse pointer"},
	{cefTypes.CEF_PERMISSION_TYPE_LOCAL_NETWORK, "network", "Connect to devices on your local network"},
	{cefTypes.CEF_PERMISSION_TYPE_LOOPBACK_NETWORK, "network", "Connect to apps on this device"},
	{cefTypes.CEF_PERMISSION_TYPE_PROTECTED_MEDIA_IDENTIFIER, "drm", "Play protected content"},
	{cefTypes.CEF_PERMISSION_TYPE_SENSORS, "sensors", "Use motion sensors"},
	{cefTypes.CEF_PERMISSION_TYPE_REGISTER_PROTOCOL_HANDLER, "protocols", "Open types of links"},
	{cefTypes.CEF_PERMISSION_TYPE_HAND_TRACKING, "xr", "Track your hands"},
	{cefTypes.CEF_PERMISSION_TYPE_AR_SESSION, "xr", "Use augmented reality"},
	{cefTypes.CEF_PERMISSION_TYPE_VR_SESSION, "xr", "Use virtual reality"},
	{cefTypes.CEF_PERMISSION_TYPE_WEB_APP_INSTALLATION, "install", "Install web apps"},
}

var mediaKinds = []kind{
	{cefTypes.CEF_MEDIA_PERMISSION_DEVICE_VIDEO_CAPTURE, "camera", "Use your camera"},
	{cefTypes.CEF_MEDIA_PERMISSION_DEVICE_AUDIO_CAPTURE, "microphone", "Use your microphone"},
	{cefTypes.CEF_MEDIA_PERMISSION_DESKTOP_VIDEO_CAPTURE, "screen", "See your screen"},
	{cefTypes.CEF_MEDIA_PERMISSION_DESKTOP_AUDIO_CAPTURE, "screen", "Hear your computer's audio"},
}

type prompt struct {
	id     int
	cefID  uint64
	tab    *Tab
	origin string
	kinds  []string
	labels []string
	answer func(allow bool)
}

type promptState struct {
	ID     int      `json:"id"`
	Host   string   `json:"host"`
	Labels []string `json:"labels"`
}

func describe(table []kind, mask uint32) (kinds, labels []string) {
	seenKind, seenLabel := map[string]bool{}, map[string]bool{}
	for _, k := range table {
		if mask&k.bit == 0 {
			continue
		}
		if !seenKind[k.name] {
			seenKind[k.name] = true
			kinds = append(kinds, k.name)
		}
		if !seenLabel[k.label] {
			seenLabel[k.label] = true
			labels = append(labels, k.label)
		}
	}
	return
}

func siteOf(origin string) string {
	u, err := url.Parse(origin)
	if err != nil || u.Host == "" {
		return strings.TrimSuffix(origin, "/")
	}
	return u.Scheme + "://" + u.Host
}

func displayHost(origin string) string {
	u, err := url.Parse(origin)
	if err != nil || u.Host == "" {
		return origin
	}
	return strings.TrimPrefix(u.Host, "www.")
}

func (s *Shell) handlePermissions(c cef.IChromium_150) {
	c.SetOnShowPermissionPrompt(func(sender lcl.IObject, browser cef.ICefBrowser, id uint64, origin string, mask uint32, callback cef.ICefPermissionPromptCallback, result *bool) {
		kinds, labels := describe(permissionKinds, mask)
		held := callback.Wrap()
		if held == 0 {
			return
		}
		*result = true
		s.ask(c, id, origin, kinds, labels, func(allow bool) {
			r := cefTypes.CEF_PERMISSION_RESULT_DENY
			if allow {
				r = cefTypes.CEF_PERMISSION_RESULT_ACCEPT
			}
			cef.PermissionPromptCallbackRef.UnWrap(held).Cont(r)
		})
	})
	c.SetOnDismissPermissionPrompt(func(sender lcl.IObject, browser cef.ICefBrowser, id uint64, result cefTypes.TCefPermissionRequestResult) {
		later(func() { s.dropPrompt(func(p *prompt) bool { return p.cefID == id && p.cefID != 0 }) })
	})
	c.SetOnRequestMediaAccessPermission(func(sender lcl.IObject, browser cef.ICefBrowser, frame cef.ICefFrame, origin string, mask uint32, callback cef.ICefMediaAccessCallback, result *bool) {
		kinds, labels := describe(mediaKinds, mask)
		held := callback.Wrap()
		if held == 0 {
			return
		}
		*result = true
		s.ask(c, 0, origin, kinds, labels, func(allow bool) {
			cb := cef.MediaAccessCallbackRef.UnWrap(held)
			if allow {
				cb.Cont(cefTypes.TCefMediaAccessPermissionTypes(mask))
			} else {
				cb.Cancel()
			}
		})
	})
}

func (s *Shell) ask(c cef.IChromium_150, cefID uint64, origin string, kinds, labels []string, answer func(bool)) {
	site := siteOf(origin)
	if len(kinds) == 0 {
		answer(false)
		return
	}
	if allow, known := s.perms.Decide(site, kinds); known {
		answer(allow)
		return
	}
	t := s.tabOf(c)
	if t == nil {
		answer(false)
		return
	}
	if t == s.active && slices.Equal(kinds, []string{"downloads"}) {
		answer(true)
		return
	}
	s.nextPrompt++
	s.prompts = append(s.prompts, &prompt{id: s.nextPrompt, cefID: cefID, tab: t, origin: site, kinds: kinds, labels: labels, answer: answer})
	if t == s.active {
		s.revealPrompt()
	}
	s.push()
}

func (s *Shell) revealPrompt() {
	if s.settings.SidebarCollapsed && !s.peeking {
		s.peek(true)
	}
}

func (s *Shell) currentPrompt() *promptState {
	for _, p := range s.prompts {
		if p.tab == s.active {
			return &promptState{ID: p.id, Host: displayHost(p.origin), Labels: p.labels}
		}
	}
	return nil
}

func (s *Shell) answerPrompt(id int, allow bool) {
	var p *prompt
	for _, x := range s.prompts {
		if x.id == id {
			p = x
		}
	}
	if p == nil {
		return
	}
	if p.tab.Private {
		s.dropPrompt(func(x *prompt) bool { return x == p })
		p.answer(allow)
		s.push()
		s.settle()
		return
	}
	_ = s.perms.Set(p.origin, p.kinds, allow)
	settled := map[*prompt]bool{}
	for _, x := range s.prompts {
		if _, known := s.perms.Decide(x.origin, x.kinds); known && x.origin == p.origin {
			settled[x] = true
		}
	}
	settled[p] = true
	s.dropPrompt(func(x *prompt) bool { return settled[x] })
	for x := range settled {
		ok, _ := s.perms.Decide(x.origin, x.kinds)
		x.answer(ok)
	}
	s.settle()
}

func (s *Shell) dropPrompt(match func(*prompt) bool) {
	kept := s.prompts[:0]
	dropped := false
	for _, p := range s.prompts {
		if match(p) {
			dropped = true
			continue
		}
		kept = append(kept, p)
	}
	s.prompts = kept
	if dropped {
		s.push()
	}
}

func (s *Shell) dropTabPrompts(t *Tab, keep string) {
	var gone []*prompt
	for _, p := range s.prompts {
		if p.tab == t && p.origin != keep {
			gone = append(gone, p)
		}
	}
	if len(gone) == 0 {
		return
	}
	s.dropPrompt(func(p *prompt) bool { return p.tab == t && p.origin != keep })
	for _, p := range gone {
		p.answer(false)
	}
}

func (s *Shell) prompting() bool {
	for _, p := range s.prompts {
		if p.tab == s.active {
			return true
		}
	}
	return s.currentSave() != nil || s.currentFill() != nil
}
