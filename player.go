package main

import (
	"github.com/ForgeLeaf/Forge"
	"github.com/ForgeLeaf/Forge/Graphics"
	"github.com/ForgeLeaf/Forge/Input"
	"github.com/go-gl/mathgl/mgl32"
)

type Player struct {
	position mgl32.Vec2
	velocity mgl32.Vec2
	speed    float32

	texture *Graphics.Texture

	keyUp    Input.Key
	keyDown  Input.Key
	keyLeft  Input.Key
	keyRight Input.Key
}

func NewPlayer(x, y float32, texture *Graphics.Texture, keyUp, keyDown, keyLeft, keyRight Input.Key) *Player {
	player := &Player{}
	player.position = mgl32.Vec2{x, y}
	player.velocity = mgl32.Vec2{}
	player.speed = 2
	player.texture = texture
	player.keyUp = keyUp
	player.keyDown = keyDown
	player.keyLeft = keyLeft
	player.keyRight = keyRight
	return player
}

func (player *Player) input(driver *Forge.Driver) {
	player.velocity[0] = 0
	player.velocity[1] = 0

	// Vertical
	if driver.Input.IsKeyPressed(player.keyUp) {
		player.velocity[1]++
	}
	if driver.Input.IsKeyPressed(player.keyDown) {
		player.velocity[1]--
	}

	// Horizontal
	if driver.Input.IsKeyPressed(player.keyLeft) {
		player.velocity[0]--
	}
	if driver.Input.IsKeyPressed(player.keyRight) {
		player.velocity[0]++
	}

	player.velocity.Normalize()
}

func (player *Player) logic(delta float32) {
	player.position[0] += delta * player.speed * player.velocity[0]
	player.position[1] += delta * player.speed * player.velocity[1]
}

func (player *Player) draw(batch *Graphics.Batch) {
	batch.Draw(player.texture, player.position[0], player.position[1], 2, 2)
}
