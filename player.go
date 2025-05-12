package main

import (
	rl "github.com/gen2brain/raylib-go/raylib"
)

const MoveSpeed = 6
const PlayerSpriteWidth = 20
const PlayerSpriteHeight = 31
type Player struct {
	Texture rl.Texture2D
	Pos rl.Vector2
}

func (p *Player) Update() {
	if rl.IsKeyDown(rl.KeyUp) {
		p.Pos.Y -= MoveSpeed
	}
	if rl.IsKeyDown(rl.KeyDown) {
		p.Pos.Y += MoveSpeed
	}
	if rl.IsKeyDown(rl.KeyLeft) {
		p.Pos.X -= MoveSpeed
	}
	if rl.IsKeyDown(rl.KeyRight) {
		p.Pos.X += MoveSpeed
	}

	// TEMP debug
	if rl.IsKeyPressed(rl.KeyP) {
		rl.TraceLog(rl.LogDebug, "player position %.0f, %.0f", p.Pos.X, p.Pos.Y)
	}
}

func (p *Player) Draw() {
	rl.DrawTexturePro(
		p.Texture,
		rl.Rectangle{
			X: 0,
			Y: 0,
			Width: PlayerSpriteWidth,
			Height: PlayerSpriteHeight,
		},
		rl.Rectangle{
			X: p.Pos.X,
			Y: p.Pos.Y,
			Width: PixelSpriteScale*PlayerSpriteWidth,
			Height: PixelSpriteScale*PlayerSpriteHeight,
		},
		rl.Vector2{
			X: PixelSpriteScale*PlayerSpriteWidth/2,
			Y: PixelSpriteScale*PlayerSpriteHeight/2,
		},
		0,
		rl.White,
	)
}
