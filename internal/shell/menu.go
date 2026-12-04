package shell

import (
	"fmt"
	"strings"

	"github.com/energye/cef/cef"
	cefTypes "github.com/energye/cef/cef/types"
	"github.com/energye/lcl/lcl"
	"github.com/energye/lcl/types"
)

const (
	menuOpenLink = cefTypes.MENU_ID_USER_FIRST + iota
	menuOpenLinkBackground
	menuCopyLink
	menuOpenImage
	menuCopyImage
	menuSearch
	menuInspect
	menuResetPermissions
	menuPip
	menuForgetPasswords
	menuOpenVideo
	menuCopyVideo
)

const pipScript = `(() => {
	const hit = document.elementFromPoint(%d, %d);
	const videos = [...document.querySelectorAll("video")];
	const v = hit && hit.closest && hit.closest("video") || videos.find((x) => !x.paused) || videos[0];
	if (!v) return;
	if (document.pictureInPictureElement === v) document.exitPictureInPicture();
	else v.requestPictureInPicture().catch(() => {});
})()`

func (s *Shell) contextMenu(c cef.IChromium_150) {
	c.SetOnBeforeContextMenu(func(sender lcl.IObject, browser cef.ICefBrowser, frame cef.ICefFrame, params cef.ICefContextMenuParams, model cef.ICefMenuModel) {
		flags := params.GetTypeFlags()
		if flags&cefTypes.CM_TYPEFLAG_EDITABLE != 0 {
			if model.GetCount() > 0 {
				model.AddSeparator()
			}
			model.AddItem(menuInspect, "Inspect")
			return
		}
		model.Clear()
		link := flags&cefTypes.CM_TYPEFLAG_LINK != 0 && params.GetLinkUrl() != ""
		image := flags&cefTypes.CM_TYPEFLAG_MEDIA != 0 && params.GetMediaType() == cefTypes.CM_MEDIATYPE_IMAGE && params.GetSourceUrl() != ""
		text := strings.TrimSpace(params.GetSelectionText())
		video := flags&cefTypes.CM_TYPEFLAG_MEDIA != 0 && params.GetMediaType() == cefTypes.CM_MEDIATYPE_VIDEO
		if video {
			model.AddItem(menuPip, "Picture in Picture")
			if src := params.GetSourceUrl(); strings.HasPrefix(src, "http") {
				model.AddItem(menuOpenVideo, "Open Video in New Tab")
				model.AddItem(menuCopyVideo, "Copy Video Address")
			}
			model.AddSeparator()
		}
		if link {
			model.AddItem(menuOpenLink, "Open Link in New Tab")
			model.AddItem(menuOpenLinkBackground, "Open Link in Background Tab")
			model.AddItem(menuCopyLink, "Copy Link Address")
			model.AddSeparator()
		}
		if image {
			model.AddItem(menuOpenImage, "Open Image in New Tab")
			model.AddItem(menuCopyImage, "Copy Image Address")
			model.AddSeparator()
		}
		if text != "" {
			model.AddItem(cefTypes.MENU_ID_COPY, "Copy")
			model.AddItem(menuSearch, "Search "+s.settings.Engine.Name()+" for “"+clip(text, 32)+"”")
			model.AddSeparator()
		}
		if !link && !image && !video && text == "" {
			model.AddItem(cefTypes.MENU_ID_BACK, "Back")
			model.SetEnabled(cefTypes.MENU_ID_BACK, browser.CanGoBack())
			model.AddItem(cefTypes.MENU_ID_FORWARD, "Forward")
			model.SetEnabled(cefTypes.MENU_ID_FORWARD, browser.CanGoForward())
			model.AddItem(cefTypes.MENU_ID_RELOAD, "Reload")
			model.AddSeparator()
			model.AddItem(cefTypes.MENU_ID_PRINT, "Print…")
			model.AddItem(cefTypes.MENU_ID_VIEW_SOURCE, "View Page Source")
			site := siteOf(frame.GetUrl())
			if len(s.perms.Kinds(site)) > 0 {
				model.AddItem(menuResetPermissions, "Reset Permissions for "+displayHost(site))
			}
			if s.vault.Has(site) {
				model.AddItem(menuForgetPasswords, "Forget Saved Passwords for "+displayHost(site))
			}
			model.AddSeparator()
		}
		model.AddItem(menuInspect, "Inspect")
	})
	c.SetOnContextMenuCommand(func(sender lcl.IObject, browser cef.ICefBrowser, frame cef.ICefFrame, params cef.ICefContextMenuParams, id int32, flags cefTypes.TCefEventFlags, result *bool) {
		var run func()
		switch id {
		case menuOpenLink:
			u := params.GetLinkUrl()
			run = func() { s.openFrom(s.tabOf(c), u, true) }
		case menuOpenLinkBackground:
			u := params.GetLinkUrl()
			run = func() { s.openFrom(s.tabOf(c), u, false) }
		case menuCopyLink:
			u := params.GetUnfilteredLinkUrl()
			run = func() { setClipboard(u) }
		case menuOpenImage:
			u := params.GetSourceUrl()
			run = func() { s.open(u, true) }
		case menuCopyImage:
			u := params.GetSourceUrl()
			run = func() { setClipboard(u) }
		case menuSearch:
			q := strings.TrimSpace(params.GetSelectionText())
			run = func() { s.open(s.settings.Engine.Query(q), true) }
		case menuPip:
			code := fmt.Sprintf(pipScript, params.GetXCoord(), params.GetYCoord())
			frame.ExecuteJavaScript(code, frame.GetUrl(), 0)
			*result = true
			return
		case menuOpenVideo:
			u := params.GetSourceUrl()
			run = func() { s.open(u, true) }
		case menuCopyVideo:
			u := params.GetSourceUrl()
			run = func() { setClipboard(u) }
		case menuForgetPasswords:
			site := siteOf(frame.GetUrl())
			run = func() { _ = s.vault.Forget(site) }
		case menuResetPermissions:
			site := siteOf(frame.GetUrl())
			run = func() { _ = s.perms.Reset(site) }
		case menuInspect:
			x, y := params.GetXCoord(), params.GetYCoord()
			run = func() {
				if t := s.tabOf(c); t != nil && t.devtools != nil {
					s.inspect(t, true)
				}
				c.ShowDevToolsWithPointWinControl(types.Point(x, y), nil)
			}
		default:
			return
		}
		*result = true
		later(run)
	})
}

func clip(s string, n int) string {
	s = strings.Join(strings.Fields(s), " ")
	if r := []rune(s); len(r) > n {
		return string(r[:n]) + "…"
	}
	return s
}
