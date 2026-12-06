package main

import (
	"embed"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"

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
	disabled := "Translate,MediaRouter,OptimizationHints,AutofillServerCommunication,InterestFeedContentSuggestions,FedCm"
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
	app.SetExternalMessagePump(false)
	app.SetMultiThreadedMessageLoop(false)
	if runtime.GOOS == "linux" {
		app.SetDisableZygote(true)
	}
	if runtime.GOOS == "windows" {
		app.SetCheckCEFFiles(false)
	}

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

func mainProcess() bool {
	for _, a := range os.Args[1:] {
		if strings.HasPrefix(a, "--type=") {
			return false
		}
	}
	return true
}
