package main

import (
	"github.com/ForgeLeaf/Forge"
	"runtime"
)

type Application struct{}

func (application *Application) Create(driver *Forge.Driver) {
	// Initialization logic goes here
}

func (application *Application) Render(driver *Forge.Driver, delta float32) {
	// Render logic goes here
}

func (application *Application) Resize(driver *Forge.Driver, width, height float32) {
	// Resize logic goes here
}

func (application *Application) Destroy(driver *Forge.Driver) {
	// Cleanup logic goes here
}

func init() {
	runtime.LockOSThread()
}

func main() {
	if err := Forge.RunSafe(&Application{}, Forge.DefaultDesktopConfig()); err != nil {
		panic(err)
	}
}
