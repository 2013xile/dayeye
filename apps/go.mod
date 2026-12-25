module dayeye.local/apps

go 1.27.5

require (
	github.com/2013xile/dayeye/core v0.0.0
	github.com/fsnotify/fsnotify v1.10.1
	github.com/spf13/cobra v1.10.2
	github.com/zalando/go-keyring v0.2.9
)

require (
	github.com/danieljoos/wincred v1.2.3 // indirect
	github.com/godbus/dbus/v5 v5.2.2 // indirect
	github.com/inconshreveable/mousetrap v1.1.0 // indirect
	github.com/spf13/pflag v1.1.0 // indirect
	golang.org/x/sys v0.50.0 // indirect
)

replace github.com/2013xile/dayeye/core v0.0.0 => ../core
