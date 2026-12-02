module m82

go 1.26.5

require (
	github.com/energye/cef v1.0.6-0.20261111101901-08f5969d9b32
	github.com/energye/energy/v3 v3.0.17
	github.com/energye/lcl v1.0.10
)

require (
	github.com/ebitengine/purego v0.10.0 // indirect
	github.com/energye/wv v1.0.10 // indirect
	github.com/godbus/dbus/v5 v5.2.2 // indirect
	golang.org/x/sys v0.30.0 // indirect
)

replace github.com/energye/energy/v3 => ./third_party/energy
