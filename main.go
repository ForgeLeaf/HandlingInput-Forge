package main

import (
	"runtime"

	"github.com/ForgeLeaf/Forge"
)

func init() {
	runtime.LockOSThread()
}

func main() {
	config := Forge.DefaultDesktopConfig()
	config.Title = "Handling Input in Forge"
	config.Width = 800
	config.Height = 500
	if err := Forge.RunSafe(&Game{}, config); err != nil {
		panic(err)
	}
}
