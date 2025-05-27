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

// TEMP default keybindings
const (
	KeyAcceptA = rl.KeyZ
	KeyAcceptB = rl.KeyEnter
	KeyAcceptC = rl.KeyKpEnter
	KeyCancelA = rl.KeyX
	KeyCancelB = rl.KeyLeftShift
	KeyCancelC = rl.KeyRightShift
	KeyMenuA = rl.KeyC
	KeyMenuB = rl.KeyLeftControl
	KeyMenuC = rl.KeyRightControl
	// movement didn't have multiple bindings in original but adding wasd for convenience
	KeyUpA = rl.KeyUp
	KeyUpB = rl.KeyW
	KeyDownA = rl.KeyDown
	KeyDownB = rl.KeyS
	KeyLeftA = rl.KeyLeft
	KeyLeftB = rl.KeyA
	KeyRightA = rl.KeyRight
	KeyRightB = rl.KeyD
)
type InputButton int
const (
	KeyAccept InputButton = iota
	KeyCancel
	KeyMenu
	KeyUp
	KeyDown
	KeyLeft
	KeyRight
)

type Direction int
const (
	FaceDown Direction = iota
	FaceRight
	FaceUp
	FaceLeft
)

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
	input := p.getInputVec()
	if !p.IsCutscene {
		p.Pos = p.move(input)
		p.BBox = rl.NewRectangle(p.Pos.X, p.Pos.Y + PlayerBBoxYOffset, PlayerSpriteWidth, PlayerBBoxHeight)
	}
	p.CheckBBox = p.calcCheckBBox()
	p.interact()
	p.handleMenu()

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

func (p *Player) getInputVec() rl.Vector2 {
	var v rl.Vector2
	// not sure if movement works exactly like UT, don't have n-key rollover keyboard to test atm
	if p.checkInput(KeyUp, true) {
		v.Y -= 1
	} else if p.checkInput(KeyDown, true) {
		v.Y += 1
	}
	if p.checkInput(KeyLeft, true) {
		v.X -= 1
	} else if p.checkInput(KeyRight, true) {
		v.X += 1
	}
	return v
}

func (p *Player) move(dir rl.Vector2) rl.Vector2 {
	// TODO: add running
	var (
		speed float32
		isRunning bool
		fps int
	)
	if p.Vel == rl.Vector2Zero() {
		speed = TurnMoveSpeed
	} else if p.checkInput(KeyCancel, true) {
		speed = RunSpeed
		isRunning = true
	} else {
		speed = MoveSpeed
	}
	// TEMP this is not how the original handles facing directions
	if dir.Y > 0 {
		p.Facing = FaceDown
	} else if dir.Y < 0 {
		p.Facing = FaceUp
	} else if dir.X < 0 {
		p.Facing = FaceLeft
	} else if dir.X > 0 {
		p.Facing = FaceRight
	}

	// NOTE may want to make animations its own function, or even its own module
	if isRunning {
		fps = PlayerRunFPS
	} else {
		fps = PlayerWalkFPS
	}

	p.Vel = rl.Vector2Scale(dir, speed)
	newPos := rl.Vector2Add(p.Pos, p.Vel)
	// FIXME: idk about bbox duplication here, make collision code better instead
	newBBoxX := rl.NewRectangle(newPos.X, p.Pos.Y + PlayerBBoxYOffset, PlayerSpriteWidth, PlayerBBoxHeight)
	newBBoxY := rl.NewRectangle(p.Pos.X, newPos.Y + PlayerBBoxYOffset, PlayerSpriteWidth, PlayerBBoxHeight)
	for i := range len(collisionBlocks) {
		if collisionBlocks[i].CheckCollision(newBBoxX) {
			switch dir.X {
				case -1:
					newPos.X = collisionBlocks[i].BBox.X + collisionBlocks[i].BBox.Width
				case 1:
					newPos.X = collisionBlocks[i].BBox.X - p.BBox.Width
			}
		}
		if collisionBlocks[i].CheckCollision(newBBoxY) {
			switch dir.Y {
				case -1:
					newPos.Y = collisionBlocks[i].BBox.Y + collisionBlocks[i].BBox.Height - PlayerBBoxYOffset
				case 1:
					newPos.Y = collisionBlocks[i].BBox.Y - p.BBox.Height - PlayerBBoxYOffset
			}
		}
		// FIXME: diagonal collisions into corners gets you stuck on the walls (and you look very jittery)
		// sometimes moving after a weird diagonal collision miss moves you within the walls too
	}

	// HACK: lots of repeated code, unnecessary re-checking, could be a good idea to just overlay a collisionblock on top of an actor
	for i := range len(interactables) {
		if interactables[i].CheckCollision(newBBoxX) {
			newPos.X = p.Pos.X
		}
		if interactables[i].CheckCollision(newBBoxY) {
			newPos.Y = p.Pos.Y
		}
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
		case FaceDown:
			// if (collision_rectangle(x + 4, y + 20, (x + sprite_width) - 4, y + sprite_height + 15, obj_interactable, 0, 1))
			x = p.Pos.X + 4
			y = p.Pos.Y + 20
			width = PlayerSpriteWidth - 8
			height = PlayerSpriteHeight - 5
		case FaceRight:
			// if (collision_rectangle(x + (sprite_width / 2), y + 19, x + sprite_width + 15, y + sprite_height, obj_interactable, 0, 1))
			x = p.Pos.X + PlayerSpriteWidth/2
			y = p.Pos.Y + 19
			width = PlayerSpriteWidth/2 + 15
			height = PlayerSpriteHeight - 19
		case FaceUp:
			// if (collision_rectangle(x + 4, (y + sprite_height) - 5, (x + sprite_width) - 4, y + 5, obj_interactable, 0, 1))
			x = p.Pos.X + 4
			y = p.Pos.Y + 5
			width = PlayerSpriteWidth - 8
			height = PlayerSpriteHeight - 5
		case FaceLeft:
			// if (collision_rectangle(x + (sprite_width / 2), y + 19, x - 15, y + sprite_height, obj_interactable, 0, 1))
			x = p.Pos.X - 15
			y = p.Pos.Y + 19
			width = PlayerSpriteWidth/2 + 15
			height = PlayerSpriteHeight - 19
	}
	return rl.NewRectangle(x, y, width, height)
}

func (p *Player) interact() {
	if !p.IsCutscene && p.checkInput(KeyAccept, false) {
		for i := range len(interactables) {
			if interactables[i].CheckCollision(p.CheckBBox) {
				// STUB
				id := interactables[i].Msg
				rl.TraceLog(rl.LogDebug, "interactable #%d msg: %s", i, msgs[id])

				// disable player movement
				p.IsCutscene = true
				p.AnimFrame = 0
				drawTestText = true
				rl.TraceLog(rl.LogDebug, "player set to cutscene mode by interacting with object")
				break
			}
		}
	}
}

func (p *Player) handleMenu() {
	// STUB: pressing C should tell you to open the menu, once that's created
	if !p.IsCutscene && p.checkInput(KeyMenu, false) {
		p.IsCutscene = true
		rl.TraceLog(rl.LogDebug, "player set to cutscene mode by opening menu")

	// TEMP normally the menu object would handle telling the player to disable cutscene mode whenever it gets closed
	} else if p.IsCutscene && (p.checkInput(KeyCancel, false) || p.checkInput(KeyMenu, false)) {
		p.IsCutscene = false
		drawTestText = false // TEMP modifying textwrite global from main.go
		textIncrement = 0 // TEMP modifying textwrite global from main.go
		rl.TraceLog(rl.LogDebug, "TEMP player unset cutscene mode from handleMenu()")
	}
}

// NOTE: probably best to be a public helper function later on since other objects (eg. menus) will check for input too
func (p *Player) checkInput(key InputButton, held bool) bool {
	var (
		check func(int32) bool
		keyA int32
		keyB int32
		keyC int32
	)
	if held {
		check = rl.IsKeyDown
	} else {
		check = rl.IsKeyPressed
	}
	switch key {
		case KeyAccept:
			keyA = KeyAcceptA
			keyB = KeyAcceptB
			keyC = KeyAcceptC
		case KeyCancel:
			keyA = KeyCancelA
			keyB = KeyCancelB
			keyC = KeyCancelC
		case KeyMenu:
			keyA = KeyMenuA
			keyB = KeyMenuB
			keyC = KeyMenuC
		case KeyUp:
			keyA = KeyUpA
			keyB = KeyUpB
			keyC = rl.KeyNull
		case KeyDown:
			keyA = KeyDownA
			keyB = KeyDownB
			keyC = rl.KeyNull
		case KeyLeft:
			keyA = KeyLeftA
			keyB = KeyLeftB
			keyC = rl.KeyNull
		case KeyRight:
			keyA = KeyRightA
			keyB = KeyRightB
			keyC = rl.KeyNull
	}
	return check(keyA) || check(keyB) || check(keyC)
}
