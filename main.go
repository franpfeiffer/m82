package main

import (
	"embed"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"sync"

	cefapi "github.com/energye/cef/cef"
	cefTypes "github.com/energye/cef/cef/types"
	"github.com/energye/energy/v3/cef"
	"github.com/energye/lcl/lcl"

	"m82/internal/shell"
	"m82/internal/store"
)

//go:embed ui
var ui embed.FS

var (
	keychain string
	version  string
)

func init() {
	runtime.LockOSThread()
}

func main() {
	paths := locateRuntime()
	if mainProcess() {
		prepareApplication()
		shell.Listen(os.Args[1:])
	}
	st, err := store.Open()
	if err != nil {
		fmt.Fprintln(os.Stderr, "m82:", err)
		os.Exit(1)
	}

	st.MockKeychain = keychain == "mock"

	app := cef.Init()
	if app == nil {
		os.Exit(1)
	}
	if paths.frameworks != "" {
		app.SetFrameworkDirPath(filepath.Join(paths.frameworks, "Chromium Embedded Framework.framework"))
		app.SetMainBundlePath(paths.app)
	}
	app.SetLogSeverity(cefTypes.LOGSEVERITY_ERROR)
	app.SetLogFile(filepath.Join(st.Dir, "m82.log"))
	if path := os.Getenv("M82_LOG"); path != "" {
		app.SetLogSeverity(cefTypes.LOGSEVERITY_WARNING)
		app.SetLogFile(path)
	}
	app.SetRootCache(st.Dir)
	app.SetCache(st.CacheDir())
	app.SetDisableBackgroundNetworking(true)
	settings := st.LoadSettings()
	disabled := "Translate,MediaRouter,OptimizationHints,AutofillServerCommunication,InterestFeedContentSuggestions,FedCm,BackForwardCache"
	if runtime.GOOS == "linux" {
		disabled += ",Vulkan,DefaultANGLEVulkan,VulkanFromANGLE"
	}
	if settings.SharedProcesses {
		disabled += ",IsolateOrigins,site-per-process"
		app.AddCustomCommandLine("disable-site-isolation-trials", "")
	}
	if dir := os.Getenv("M82_LOAD_EXTENSION"); dir != "" {
		disabled += ",DisableLoadExtensionCommandLineSwitch"
		app.AddCustomCommandLine("load-extension", dir)
	}
	app.SetDisableFeatures(disabled)
	app.AddCustomCommandLine("process-per-site", "")
	if keychain == "mock" {
		app.AddCustomCommandLine("use-mock-keychain", "")
	}
	if port := os.Getenv("M82_DEBUG_PORT"); port != "" {
		app.AddCustomCommandLine("remote-debugging-port", port)
		app.AddCustomCommandLine("remote-allow-origins", "http://127.0.0.1:"+port)
	}
	if a, ok := app.ICefApplication.(cefapi.ICefApplication_150); ok && runtime.GOOS != "darwin" {
		a.SetOnAlreadyRunningAppRelaunch(func(cl cefapi.ICefCommandLine, dir string, result *bool) {
			args := lcl.AsStrings(lcl.NewStringList())
			cl.GetArguments(&args)
			var out []string
			for i := int32(0); i < args.Count(); i++ {
				out = append(out, args.Strings(i))
			}
			args.Free()
			shell.Listen(out)
			*result = true
		})
	}
	if os.Getenv("M82_GPU") != "0" && !settings.NoGPU {
		app.SetEnableGPU(true)
	}
	app.SetExternalMessagePump(false)
	app.SetMultiThreadedMessageLoop(false)
	if runtime.GOOS == "linux" {
		app.SetDisableZygote(true)
	}
	if runtime.GOOS == "windows" {
		app.SetCheckCEFFiles(false)
	}

	aacJS := youtubeAAC()
	app.SetOnContextCreated(func(browser cefapi.ICefBrowser, frame cefapi.ICefFrame, ctx cefapi.ICefv8Context) {
		if frame.IsMain() {
			pm := cefapi.ProcessMessageRef.New("m82pid")
			args := pm.GetArgumentList()
			args.SetInt(0, int32(os.Getpid()))
			frame.SendProcessMessage(cefTypes.PID_BROWSER, pm)
			args.Release()
			pm.Release()
		}
		if u, err := url.Parse(frame.GetUrl()); err == nil && youtube(u.Hostname()) {
			if !settings.AV1 {
				frame.ExecuteJavaScript(noAV1, "", 0)
			}
			frame.ExecuteJavaScript(aacJS, "", 0)
		}
		if u, err := url.Parse(frame.GetUrl()); err == nil && u.Hostname() == "web.whatsapp.com" {
			frame.ExecuteJavaScript(h264JS(), "", 0)
		}
	})

	switch {
	case app.IsMainProcess():
		sh := shell.New(st, ui, app.QuitMessageLoop, version)
		app.SetOnContextInitializedEvent(sh.Start)
		if app.StartMainProcess() {
			app.RunMessageLoop()
		}
	case runtime.GOOS == "darwin" || app.BrowserSubprocessPath() != "":
		app.StartSubProcess()
	default:
		app.StartMainProcess()
	}
}

const noAV1 = `(() => {
    const av1 = (t) => /av01/i.test(String(t));
    const ms = window.MediaSource;
    if (ms && ms.isTypeSupported) {
        const supported = ms.isTypeSupported.bind(ms);
        ms.isTypeSupported = (t) => !av1(t) && supported(t);
    }
    const mc = navigator.mediaCapabilities;
    if (mc && mc.decodingInfo) {
        const info = mc.decodingInfo.bind(mc);
        mc.decodingInfo = (c) => c && c.video && av1(c.video.contentType) ? Promise.resolve({ supported: false, smooth: false, powerEfficient: false }) : info(c);
    }
    const play = HTMLMediaElement.prototype.canPlayType;
    HTMLMediaElement.prototype.canPlayType = function (t) { return av1(t) ? "" : play.call(this, t); };
})();`

func youtubeAAC() string {
	dec, _ := ui.ReadFile("ui/aac.js")
	mse, _ := ui.ReadFile("ui/mse.js")
	return "(() => {\nlet load;\nfunction Transcoder() {\nload = load || (() => {\n" + string(dec) + "\nreturn Transcoder;\n})();\nreturn new load();\n}\n" + string(mse) + "})();"
}

var h264JS = sync.OnceValue(func() string {
	dec, _ := ui.ReadFile("ui/aac.js")
	worker, _ := ui.ReadFile("ui/h264.js")
	page, _ := ui.ReadFile("ui/h264page.js")
	wasm, _ := ui.ReadFile("ui/h264.wasm")
	src, _ := json.Marshal(string(dec) + "\n" + string(worker))
	return "(() => {\nconst WORKER = " + string(src) + ";\nconst WASM = \"" + base64.StdEncoding.EncodeToString(wasm) + "\";\n" + string(page) + "})();"
})

func youtube(host string) bool {
	return host == "youtube.com" || strings.HasSuffix(host, ".youtube.com") || host == "youtube-nocookie.com" || strings.HasSuffix(host, ".youtube-nocookie.com")
}

func mainProcess() bool {
	for _, a := range os.Args[1:] {
		if strings.HasPrefix(a, "--type=") {
			return false
		}
	}
	return true
}
