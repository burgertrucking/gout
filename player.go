package main

import (
	rl "github.com/gen2brain/raylib-go/raylib"
)

const (
	TurnMoveSpeed = 2 // speed when turning around
	MoveSpeed = 3
	RunSpeed = 5
	PlayerSpriteWidth = 20
	PlayerSpriteHeight = 31 // FIXME this is just for rendering, "actual" player height is 30
	PlayerBBoxHeight = 14
	PlayerBBoxYOffset = 18 - 1 // TEMP the -1 is because the sprite height is different than the original game
	PlayerWalkFPS = 5
	PlayerRunFPS = 7 // TEMP need to add run animations
)

type Direction int
const (
	Down Direction = iota
	Right
	Up
	Left
)

type PlayerInput struct {
	Dir rl.Vector2
	InteractHeld bool
	CancelHeld bool
	MenuHeld bool
}

type Player struct {
	Texture rl.Texture2D
	BBox rl.Rectangle
	CheckBBox rl.Rectangle
	Pos rl.Vector2
	Vel rl.Vector2 // NOTE: may not be needed?
	Facing Direction
	AnimFrame int
	FrameCount int
	IsCutscene bool // idle state, menus/textboxes/etc. are counted as "cutscenes" in original
}

func (p *Player) Update() {
	input := p.readInputs()
	if !p.IsCutscene {
		p.Pos = p.move(input)
		p.BBox = rl.NewRectangle(p.Pos.X, p.Pos.Y + PlayerBBoxYOffset, PlayerSpriteWidth, PlayerBBoxHeight)
	}
	p.CheckBBox = p.calcCheckBBox()
	p.interact(input)

	// TEMP debug
	if rl.IsKeyPressed(rl.KeyP) {
		rl.TraceLog(rl.LogDebug, "player position %.3f, %.3f", p.Pos.X, p.Pos.Y)
	}
}

func (p *Player) Draw() {
	// TODO handle animations
	rl.DrawTexturePro(
		p.Texture,
		rl.NewRectangle(
			float32(p.AnimFrame)*PlayerSpriteWidth, float32(p.Facing)*PlayerSpriteHeight,
			PlayerSpriteWidth, PlayerSpriteHeight,
		),
		rl.NewRectangle(p.Pos.X, p.Pos.Y, PlayerSpriteWidth, PlayerSpriteHeight),
		rl.Vector2Zero(),
		0,
		rl.White,
	)

	// TEMP: draw bbox, dependent on global declared in main.go
	if drawCollisionHitboxes {
		rl.DrawRectangleLinesEx(p.BBox, 1, rl.Green)
		rl.DrawRectangleLinesEx(p.CheckBBox, 1, rl.SkyBlue)
	}
}

func (p *Player) readInputs() PlayerInput {
	var input PlayerInput

	// not sure if movement works exactly like UT, don't have n-key rollover keyboard to test atm
	if rl.IsKeyDown(rl.KeyUp) {
		input.Dir.Y -= 1
	} else if rl.IsKeyDown(rl.KeyDown) {
		input.Dir.Y += 1
	}
	if rl.IsKeyDown(rl.KeyLeft) {
		input.Dir.X -= 1
	} else if rl.IsKeyDown(rl.KeyRight) {
		input.Dir.X += 1
	}

	// FIXME holding c and x at the same time lets you stutterstep, likely need to use iskeypressed instead of down in some cases
	if rl.IsKeyDown(rl.KeyZ) || rl.IsKeyDown(rl.KeyEnter) {
		input.InteractHeld = true
	}
	if rl.IsKeyDown(rl.KeyX) || rl.IsKeyDown(rl.KeyRightShift) || rl.IsKeyDown(rl.KeyLeftShift) {
		input.CancelHeld = true
	}
	if rl.IsKeyDown(rl.KeyC) || rl.IsKeyDown(rl.KeyRightControl) || rl.IsKeyDown(rl.KeyLeftControl) {
		input.MenuHeld = true
	}

	return input
}

func (p *Player) move(input PlayerInput) rl.Vector2 {
	// TODO: add running
	var (
		speed float32
		isRunning bool
		fps int
	)
	if p.Vel == rl.Vector2Zero() {
		speed = TurnMoveSpeed
	} else if input.CancelHeld {
		speed = RunSpeed
		isRunning = true
	} else {
		speed = MoveSpeed
	}
	// TEMP this is not how the original handles facing directions
	if input.Dir.Y > 0 {
		p.Facing = Down
	} else if input.Dir.Y < 0 {
		p.Facing = Up
	} else if input.Dir.X < 0 {
		p.Facing = Left
	} else if input.Dir.X > 0 {
		p.Facing = Right
	}

	// NOTE may want to make animations its own function, or even its own module
	if isRunning {
		fps = PlayerRunFPS
	} else {
		fps = PlayerWalkFPS
	}

	p.Vel = rl.Vector2Scale(input.Dir, speed)
	newPos := rl.Vector2Add(p.Pos, p.Vel)
	// FIXME: idk about bbox duplication here, make collision code better instead
	newBBoxX := rl.NewRectangle(newPos.X, p.Pos.Y + PlayerBBoxYOffset, PlayerSpriteWidth, PlayerBBoxHeight)
	newBBoxY := rl.NewRectangle(p.Pos.X, newPos.Y + PlayerBBoxYOffset, PlayerSpriteWidth, PlayerBBoxHeight)
	for i := range len(collisionBlocks) {
		if collisionBlocks[i].CheckCollision(newBBoxX) {
			switch input.Dir.X {
				case -1:
					newPos.X = collisionBlocks[i].BBox.X + collisionBlocks[i].BBox.Width
				case 1:
					newPos.X = collisionBlocks[i].BBox.X - p.BBox.Width
			}
			// NOTE: original game seems to actually use the below
			// newPos.X = p.Pos.X
		}
		if collisionBlocks[i].CheckCollision(newBBoxY) {
			switch input.Dir.Y {
				case -1:
					newPos.Y = collisionBlocks[i].BBox.Y + collisionBlocks[i].BBox.Height - PlayerBBoxYOffset
				case 1:
					newPos.Y = collisionBlocks[i].BBox.Y - p.BBox.Height - PlayerBBoxYOffset
			}
			// NOTE: original game seems to actually use the below
			// newPos.Y = p.Pos.Y
		}
		// FIXME: diagonal collisions into corners gets you stuck on the walls (and you look very jittery)
		// sometimes moving after a weird diagonal collision miss moves you within the walls too
	}

	if newPos != p.Pos {
		p.FrameCount++
		if p.FrameCount >= 30/fps {
			p.FrameCount = 0
			p.AnimFrame++
			if p.AnimFrame >= 4 {
				p.AnimFrame = 0
			}
		}
	} else {
		p.AnimFrame = 0
		p.FrameCount = 0
	}

	return newPos
}

func (p *Player) calcCheckBBox() rl.Rectangle {

	// STUB: box for checking interactables, doesnt do anything yet
	var (
		x float32
		y float32
		width float32
		height float32
	)
	// TEMP: there's probably a cleaner way to calculate this than hardcoding cases like this
	switch p.Facing {
		case Down:
			// if (collision_rectangle(x + 4, y + 20, (x + sprite_width) - 4, y + sprite_height + 15, obj_interactable, 0, 1))
			x = p.Pos.X + 4
			y = p.Pos.Y + 20
			width = PlayerSpriteWidth - 8
			height = PlayerSpriteHeight - 5
		case Right:
			// if (collision_rectangle(x + (sprite_width / 2), y + 19, x + sprite_width + 15, y + sprite_height, obj_interactable, 0, 1))
			x = p.Pos.X + PlayerSpriteWidth/2
			y = p.Pos.Y + 19
			width = PlayerSpriteWidth/2 + 15
			height = PlayerSpriteHeight - 19
		case Up:
			// if (collision_rectangle(x + 4, (y + sprite_height) - 5, (x + sprite_width) - 4, y + 5, obj_interactable, 0, 1))
			x = p.Pos.X + 4
			y = p.Pos.Y + 5
			width = PlayerSpriteWidth - 8
			height = PlayerSpriteHeight - 5
		case Left:
			// if (collision_rectangle(x + (sprite_width / 2), y + 19, x - 15, y + sprite_height, obj_interactable, 0, 1))
			x = p.Pos.X - 15
			y = p.Pos.Y + 19
			width = PlayerSpriteWidth/2 + 15
			height = PlayerSpriteHeight - 19
	}
	return rl.NewRectangle(x, y, width, height)
}

func (p *Player) interact(input PlayerInput) {
	if !p.IsCutscene && input.InteractHeld {
		for i := range len(interactables) {
			if interactables[i].CheckCollision(p.CheckBBox) {
				// STUB
				id := interactables[i].Msg
				rl.TraceLog(rl.LogDebug, "interactable #%d msg: %s", i, msgs[id])

				// disable player movement
				p.IsCutscene = true
				p.AnimFrame = 0
				drawTestText = true
				rl.TraceLog(rl.LogDebug, "player set to interact mode (press X to exit)")
				break
			}
		}
	// STUB so you can exit interact state, this would normally open up the menu
	} else if p.IsCutscene && input.CancelHeld {
		p.IsCutscene = false
		drawTestText = false
		textIncrement = 0
		rl.TraceLog(rl.LogDebug, "player unset interact mode")
	}
}
