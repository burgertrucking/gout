package input

import (
	rl "github.com/gen2brain/raylib-go/raylib"
)

// Default keybindings, maybe make variable later (for custom keybindings)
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

func CheckInput(key InputButton, held bool) bool {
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
