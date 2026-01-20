package main

import (
	"encoding/json"
	"fmt"
	"log"
	"os"
	"syscall"
	"time"
	"unsafe"

	"github.com/micmonay/keybd_event"
)

var (
	user32           = syscall.NewLazyDLL("user32.dll")
	xinput           = syscall.NewLazyDLL("xinput1_4.dll")
	procSetCursorPos = user32.NewProc("SetCursorPos")
	procGetCursorPos = user32.NewProc("GetCursorPos")
	procMouseEvent   = user32.NewProc("mouse_event")
	procXInputGetState = xinput.NewProc("XInputGetState")
)

const (
	MOUSEEVENTF_LEFTDOWN  = 0x0002
	MOUSEEVENTF_LEFTUP    = 0x0004
	MOUSEEVENTF_RIGHTDOWN = 0x0008
	MOUSEEVENTF_RIGHTUP   = 0x0010

	XINPUT_GAMEPAD_DPAD_UP        = 0x0001
	XINPUT_GAMEPAD_DPAD_DOWN      = 0x0002
	XINPUT_GAMEPAD_DPAD_LEFT      = 0x0004
	XINPUT_GAMEPAD_DPAD_RIGHT     = 0x0008
	XINPUT_GAMEPAD_START          = 0x0010
	XINPUT_GAMEPAD_BACK           = 0x0020
	XINPUT_GAMEPAD_LEFT_THUMB     = 0x0040
	XINPUT_GAMEPAD_RIGHT_THUMB    = 0x0080
	XINPUT_GAMEPAD_LEFT_SHOULDER  = 0x0100
	XINPUT_GAMEPAD_RIGHT_SHOULDER = 0x0200
	XINPUT_GAMEPAD_A              = 0x1000
	XINPUT_GAMEPAD_B              = 0x2000
	XINPUT_GAMEPAD_X              = 0x4000
	XINPUT_GAMEPAD_Y              = 0x8000
)

type POINT struct {
	X, Y int32
}

type XINPUT_GAMEPAD struct {
	Buttons      uint16
	LeftTrigger  uint8
	RightTrigger uint8
	ThumbLX      int16
	ThumbLY      int16
	ThumbRX      int16
	ThumbRY      int16
}

type XINPUT_STATE struct {
	PacketNumber uint32
	Gamepad      XINPUT_GAMEPAD
}

type MouseConfig struct {
	Stick       string `json:"stick"`
	Sensitivity int    `json:"sensitivity"`
	Deadzone    int    `json:"deadzone"`
}

type Config struct {
	ControllerID   int               `json:"controller_id"`
	PollIntervalMs int               `json:"poll_interval_ms"`
	Buttons        map[string]string `json:"buttons"`
	Mouse          MouseConfig       `json:"mouse"`
}

type ButtonState struct {
	pressed bool
}

type StickKeyState struct {
	up, down, left, right bool
}

var buttonMap = map[string]uint16{
	"a":              XINPUT_GAMEPAD_A,
	"b":              XINPUT_GAMEPAD_B,
	"x":              XINPUT_GAMEPAD_X,
	"y":              XINPUT_GAMEPAD_Y,
	"lb":             XINPUT_GAMEPAD_LEFT_SHOULDER,
	"rb":             XINPUT_GAMEPAD_RIGHT_SHOULDER,
	"back":           XINPUT_GAMEPAD_BACK,
	"start":          XINPUT_GAMEPAD_START,
	"left_thumb":     XINPUT_GAMEPAD_LEFT_THUMB,
	"right_thumb":    XINPUT_GAMEPAD_RIGHT_THUMB,
	"dpad_up":        XINPUT_GAMEPAD_DPAD_UP,
	"dpad_down":      XINPUT_GAMEPAD_DPAD_DOWN,
	"dpad_left":      XINPUT_GAMEPAD_DPAD_LEFT,
	"dpad_right":     XINPUT_GAMEPAD_DPAD_RIGHT,
}

var keyMap = map[string]int{
	"space":  keybd_event.VK_SPACE,
	"escape": keybd_event.VK_ESC,
	"enter":  keybd_event.VK_ENTER,
	"tab":    keybd_event.VK_TAB,
	"1":      keybd_event.VK_1,
	"2":      keybd_event.VK_2,
	"3":      keybd_event.VK_3,
	"4":      keybd_event.VK_4,
	"5":      keybd_event.VK_5,
	"6":      keybd_event.VK_6,
	"7":      keybd_event.VK_7,
	"8":      keybd_event.VK_8,
	"9":      keybd_event.VK_9,
	"0":      keybd_event.VK_0,
	"f1":     keybd_event.VK_F1,
	"f2":     keybd_event.VK_F2,
	"f3":     keybd_event.VK_F3,
	"f4":     keybd_event.VK_F4,
	"f5":     keybd_event.VK_F5,
	"f6":     keybd_event.VK_F6,
	"f7":     keybd_event.VK_F7,
	"f8":     keybd_event.VK_F8,
	"f9":     keybd_event.VK_F9,
	"f10":    keybd_event.VK_F10,
	"f11":    keybd_event.VK_F11,
	"f12":    keybd_event.VK_F12,
	"a":      keybd_event.VK_A,
	"b":      keybd_event.VK_B,
	"c":      keybd_event.VK_C,
	"d":      keybd_event.VK_D,
	"e":      keybd_event.VK_E,
	"f":      keybd_event.VK_F,
	"g":      keybd_event.VK_G,
	"h":      keybd_event.VK_H,
	"i":      keybd_event.VK_I,
	"j":      keybd_event.VK_J,
	"k":      keybd_event.VK_K,
	"l":      keybd_event.VK_L,
	"m":      keybd_event.VK_M,
	"n":      keybd_event.VK_N,
	"o":      keybd_event.VK_O,
	"p":      keybd_event.VK_P,
	"q":      keybd_event.VK_Q,
	"r":      keybd_event.VK_R,
	"s":      keybd_event.VK_S,
	"t":      keybd_event.VK_T,
	"u":      keybd_event.VK_U,
	"v":      keybd_event.VK_V,
	"w":      keybd_event.VK_W,
	"x":      keybd_event.VK_X,
	"y":      keybd_event.VK_Y,
	"z":      keybd_event.VK_Z,
}

var kb keybd_event.KeyBonding
var fKeyIndex = 0 // Current F-key index (0 = F1, 11 = F12)

var fKeys = []int{
	keybd_event.VK_F1, keybd_event.VK_F2, keybd_event.VK_F3, keybd_event.VK_F4,
	keybd_event.VK_F5, keybd_event.VK_F6, keybd_event.VK_F7, keybd_event.VK_F8,
	keybd_event.VK_F9, keybd_event.VK_F10, keybd_event.VK_F11, keybd_event.VK_F12,
}

func loadConfig(path string) (*Config, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}

	var config Config
	if err := json.Unmarshal(data, &config); err != nil {
		return nil, err
	}

	return &config, nil
}

func getCursorPos() (int, int) {
	var pt POINT
	procGetCursorPos.Call(uintptr(unsafe.Pointer(&pt)))
	return int(pt.X), int(pt.Y)
}

func setCursorPos(x, y int) {
	procSetCursorPos.Call(uintptr(x), uintptr(y))
}

func mouseDown(button string) {
	if button == "left" {
		procMouseEvent.Call(MOUSEEVENTF_LEFTDOWN, 0, 0, 0, 0)
	} else if button == "right" {
		procMouseEvent.Call(MOUSEEVENTF_RIGHTDOWN, 0, 0, 0, 0)
	}
}

func mouseUp(button string) {
	if button == "left" {
		procMouseEvent.Call(MOUSEEVENTF_LEFTUP, 0, 0, 0, 0)
	} else if button == "right" {
		procMouseEvent.Call(MOUSEEVENTF_RIGHTUP, 0, 0, 0, 0)
	}
}

func xinputGetState(controllerID int) (*XINPUT_STATE, error) {
	var state XINPUT_STATE
	ret, _, _ := procXInputGetState.Call(
		uintptr(controllerID),
		uintptr(unsafe.Pointer(&state)),
	)
	if ret != 0 {
		return nil, fmt.Errorf("controller %d not connected (error %d)", controllerID, ret)
	}
	return &state, nil
}

func main() {
	var err error
	kb, err = keybd_event.NewKeyBonding()
	if err != nil {
		log.Fatalf("Failed to create keyboard: %v", err)
	}

	config, err := loadConfig("keybinds.json")
	if err != nil {
		log.Fatalf("Failed to load config: %v", err)
	}

	// Test controller connection
	_, err = xinputGetState(config.ControllerID)
	if err != nil {
		log.Fatalf("Failed to connect to controller: %v", err)
	}

	fmt.Printf("Connected to Xbox controller %d\n", config.ControllerID)
	fmt.Println("Listening for input... Press Ctrl+C to exit.")

	buttonStates := make(map[uint16]*ButtonState)
	rightStickState := &StickKeyState{}

	ticker := time.NewTicker(time.Duration(config.PollIntervalMs) * time.Millisecond)
	defer ticker.Stop()

	lastDebug := time.Now()
	for range ticker.C {
		state, err := xinputGetState(config.ControllerID)
		if err != nil {
			log.Printf("Error reading controller: %v", err)
			continue
		}

		gp := state.Gamepad

		// Debug output
		if gp.Buttons != 0 || time.Since(lastDebug) > 500*time.Millisecond {
			fmt.Printf("Buttons: %016b | LX:%6d LY:%6d | RX:%6d RY:%6d | LT:%3d RT:%3d\n",
				gp.Buttons, gp.ThumbLX, gp.ThumbLY, gp.ThumbRX, gp.ThumbRY,
				gp.LeftTrigger, gp.RightTrigger)
			lastDebug = time.Now()
		}

		handleButtons(gp, config, buttonStates)
		handleMouse(gp, config)
		handleRightStickArrows(gp, config, rightStickState)
	}
}

func handleButtons(gp XINPUT_GAMEPAD, config *Config, buttonStates map[uint16]*ButtonState) {
	for btnName, action := range config.Buttons {
		xinputBtn, exists := buttonMap[btnName]
		if !exists {
			continue
		}

		if buttonStates[xinputBtn] == nil {
			buttonStates[xinputBtn] = &ButtonState{}
		}

		pressed := gp.Buttons&xinputBtn != 0

		if pressed && !buttonStates[xinputBtn].pressed {
			handleButtonDown(action)
			buttonStates[xinputBtn].pressed = true
		} else if !pressed && buttonStates[xinputBtn].pressed {
			handleButtonUp(action)
			buttonStates[xinputBtn].pressed = false
		}
	}
}

func handleButtonDown(action string) {
	switch action {
	case "left_click":
		mouseDown("left")
	case "right_click":
		mouseDown("right")
	case "f_cycle_next":
		fKeyIndex++
		if fKeyIndex > 11 {
			fKeyIndex = 11
		}
		kb.SetKeys(fKeys[fKeyIndex])
		kb.Press()
		fmt.Printf("F-Key: F%d\n", fKeyIndex+1)
	case "f_cycle_prev":
		fKeyIndex--
		if fKeyIndex < 0 {
			fKeyIndex = 0
		}
		kb.SetKeys(fKeys[fKeyIndex])
		kb.Press()
		fmt.Printf("F-Key: F%d\n", fKeyIndex+1)
	case "f1":
		fKeyIndex = 0
		kb.SetKeys(fKeys[0])
		kb.Press()
		fmt.Printf("F-Key: F1 (reset)\n")
	default:
		if vk, ok := keyMap[action]; ok {
			kb.SetKeys(vk)
			kb.Press()
		}
	}
}

func handleButtonUp(action string) {
	switch action {
	case "left_click":
		mouseUp("left")
	case "right_click":
		mouseUp("right")
	case "f_cycle_next", "f_cycle_prev":
		kb.SetKeys(fKeys[fKeyIndex])
		kb.Release()
	case "f1":
		kb.SetKeys(fKeys[0])
		kb.Release()
	default:
		if vk, ok := keyMap[action]; ok {
			kb.SetKeys(vk)
			kb.Release()
		}
	}
}

func handleMouse(gp XINPUT_GAMEPAD, config *Config) {
	var axisX, axisY int16
	if config.Mouse.Stick == "right" {
		axisX = gp.ThumbRX
		axisY = gp.ThumbRY
	} else {
		axisX = gp.ThumbLX
		axisY = gp.ThumbLY
	}

	deadzone := int16(config.Mouse.Deadzone)
	if abs16(axisX) < deadzone && abs16(axisY) < deadzone {
		return
	}

	sensitivity := float64(config.Mouse.Sensitivity)
	maxAxis := 32767.0

	dx := int(float64(axisX) / maxAxis * sensitivity)
	dy := int(float64(-axisY) / maxAxis * sensitivity) // Invert Y

	if dx != 0 || dy != 0 {
		x, y := getCursorPos()
		setCursorPos(x+dx, y+dy)
	}
}

func abs16(x int16) int16 {
	if x < 0 {
		return -x
	}
	return x
}

func handleRightStickArrows(gp XINPUT_GAMEPAD, config *Config, state *StickKeyState) {
	deadzone := int16(config.Mouse.Deadzone)

	// Up
	upPressed := gp.ThumbRY > deadzone
	if upPressed && !state.up {
		kb.SetKeys(keybd_event.VK_UP)
		kb.Press()
		state.up = true
	} else if !upPressed && state.up {
		kb.SetKeys(keybd_event.VK_UP)
		kb.Release()
		state.up = false
	}

	// Down
	downPressed := gp.ThumbRY < -deadzone
	if downPressed && !state.down {
		kb.SetKeys(keybd_event.VK_DOWN)
		kb.Press()
		state.down = true
	} else if !downPressed && state.down {
		kb.SetKeys(keybd_event.VK_DOWN)
		kb.Release()
		state.down = false
	}

	// Left
	leftPressed := gp.ThumbRX < -deadzone
	if leftPressed && !state.left {
		kb.SetKeys(keybd_event.VK_LEFT)
		kb.Press()
		state.left = true
	} else if !leftPressed && state.left {
		kb.SetKeys(keybd_event.VK_LEFT)
		kb.Release()
		state.left = false
	}

	// Right
	rightPressed := gp.ThumbRX > deadzone
	if rightPressed && !state.right {
		kb.SetKeys(keybd_event.VK_RIGHT)
		kb.Press()
		state.right = true
	} else if !rightPressed && state.right {
		kb.SetKeys(keybd_event.VK_RIGHT)
		kb.Release()
		state.right = false
	}
}
