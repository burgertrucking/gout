package main

import (
	rl "github.com/gen2brain/raylib-go/raylib"
)

const MoveSpeed = 6
const PlayerSpriteWidth = 20
const PlayerSpriteHeight = 31
type Player struct {
	Sprite rl.Texture2D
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
}

func (p *Player) Draw() {
	rl.DrawTexturePro(
		p.Sprite,
		rl.Rectangle{
			X: 0,
			Y: 0,
			Width: PlayerSpriteWidth,
			Height: PlayerSpriteHeight,
		},
		rl.Rectangle{
			X: p.Pos.X,
			Y: p.Pos.Y,
			Width: PlayerSpriteWidth*2,
			Height: PlayerSpriteHeight*2,
		},
		rl.Vector2{
			X: PlayerSpriteWidth/2,
			Y: PlayerSpriteHeight/2,
		},
		0,
		rl.White,
	)
}
