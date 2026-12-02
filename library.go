package main

import (
	"os"
	"path/filepath"
	"runtime"

	"github.com/energye/lcl/api/libname"
)

type bundlePaths struct {
	frameworks string
	app        string
}

func locateRuntime() (b bundlePaths) {
	exe, err := os.Executable()
	if err != nil {
		return
	}
	if exe, err = filepath.EvalSymlinks(exe); err != nil {
		return
	}
	dir := filepath.Dir(exe)
	switch runtime.GOOS {
	case "darwin":
		name := "libenergy-" + runtime.GOARCH + ".dylib"
		for d := dir; d != filepath.Dir(d); d = filepath.Dir(d) {
			if p := filepath.Join(d, "Frameworks", name); exists(p) {
				libname.LibName = p
				b.frameworks = filepath.Join(d, "Frameworks")
				b.app = filepath.Dir(d)
				return
			}
		}
	case "linux":
		libname.UseWS = "gtk3"
		if p := filepath.Join(dir, "libenergy-gtk3.so"); exists(p) {
			libname.LibName = p
		}
	case "windows":
		if p := filepath.Join(dir, "libenergy-"+runtime.GOARCH+".dll"); exists(p) {
			libname.LibName = p
		}
	}
	return
}

func exists(p string) bool {
	_, err := os.Stat(p)
	return err == nil
}
