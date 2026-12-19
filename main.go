package main

import (
	"crypto/rand"
	"fmt"
	"math/big"
	"os"
	"os/signal"
	"syscall"
	"time"
	"unsafe"
)

// ANSI Escape Codes for Red Theme
const (
	ClearScreen = "\033[H\033[2J"
	HideCursor  = "\033[?25l"
	ShowCursor  = "\033[?25h"
	ResetColor  = "\033[0m"
	BrightWhite = "\033[97m"   // Head of the stream
	BrightRed   = "\033[91;1m" // Body of the stream
	DarkRed     = "\033[31m"   // Fading tail
)

var runes = []rune("0123456789ABCDEFGHIJKLMNOPQRSTUVWXYZｱｲｳｴｵｶｷｸｹｺｻｼｽｾｿﾀﾁﾂﾃﾄﾅﾆﾇﾈﾉﾊﾋﾌﾍﾎﾏﾐﾑﾒﾓﾔﾕﾖﾗﾘﾙﾚﾛﾜﾝ")

type winsize struct {
	Row    uint16
	Col    uint16
	Xpixel uint16
	Ypixel uint16
}

type Trail struct {
	X        int
	Y        int
	Speed    int
	Length   int
	LastTick time.Time
}

func randomInt(max int) int {
	if max <= 0 {
		return 0
	}
	n, _ := rand.Int(rand.Reader, big.NewInt(int64(max)))
	return int(n.Int64())
}

// getTerminalSize queries the terminal window via ioctl system call
func getTerminalSize() (int, int) {
	ws := &winsize{}
	ret, _, _ := syscall.Syscall(syscall.SYS_IOCTL,
		uintptr(syscall.Stdout),
		uintptr(syscall.TIOCGWINSZ),
		uintptr(unsafe.Pointer(ws)))

	if int(ret) == -1 {
		return 80, 24 // Fallback
	}
	return int(ws.Col), int(ws.Row)
}

func createTrail(x, height int) *Trail {
	return &Trail{
		X:        x,
		Y:        randomInt(height) - height,
		Speed:    randomInt(3) + 1,
		Length:   randomInt(12) + 5,
		LastTick: time.Now(),
	}
}

func main() {
	// Clean up terminal on interrupt
	exitChan := make(chan os.Signal, 1)
	signal.Notify(exitChan, os.Interrupt, syscall.SIGTERM)
	go func() {
		<-exitChan
		fmt.Print(ShowCursor + ResetColor + ClearScreen)
		os.Exit(0)
	}()

	// Setup channel to listen for terminal resizing events
	resizeChan := make(chan os.Signal, 1)
	signal.Notify(resizeChan, syscall.SIGWINCH)

	fmt.Print(HideCursor + ClearScreen)

	// Fetch initial size
	width, height := getTerminalSize()
	trails := make([]*Trail, width)
	for i := 0; i < width; i++ {
		trails[i] = createTrail(i+1, height)
	}

	ticker := time.NewTicker(30 * time.Millisecond)
	defer ticker.Stop()

	for {
		select {
		case <-resizeChan:
			// Recalculate size and clear screen to avoid artifact ghosting
			newWidth, newHeight := getTerminalSize()
			fmt.Print(ClearScreen)

			// Adapt the trails array to the new screen layout
			if newWidth != width {
				newTrails := make([]*Trail, newWidth)
				for i := 0; i < newWidth; i++ {
					if i < len(trails) {
						newTrails[i] = trails[i] // Keep existing trail status
					} else {
						newTrails[i] = createTrail(i+1, newHeight) // Append new columns
					}
				}
				trails = newTrails
			}
			width, height = newWidth, newHeight

		case <-ticker.C:
			for _, t := range trails {
				if t == nil {
					continue
				}

				// Speed control gating
				if time.Since(t.LastTick) < time.Duration(t.Speed)*30*time.Millisecond {
					continue
				}
				t.LastTick = time.Now()

				// Clean trailing text remnants
				if t.Y-t.Length > 0 && t.Y-t.Length <= height {
					fmt.Printf("\033[%d;%dH ", t.Y-t.Length, t.X)
				}

				// Draw fading red tail
				for i := 4; i < t.Length; i++ {
					drawY := t.Y - i
					if drawY > 0 && drawY <= height && t.X <= width {
						fmt.Printf("\033[%d;%dH%s%c", drawY, t.X, DarkRed, runes[randomInt(len(runes))])
					}
				}

				// Draw mid-stream bright red body
				for i := 1; i <= 3; i++ {
					drawY := t.Y - i
					if drawY > 0 && drawY <= height && t.X <= width {
						fmt.Printf("\033[%d;%dH%s%c", drawY, t.X, BrightRed, runes[randomInt(len(runes))])
					}
				}

				// Draw glowing white rain head
				if t.Y > 0 && t.Y <= height && t.X <= width {
					fmt.Printf("\033[%d;%dH%s%c", t.Y, t.X, BrightWhite, runes[randomInt(len(runes))])
				}

				t.Y++

				// Standard overflow recycling loop
				if t.Y-t.Length > height {
					t.Y = 0
					t.Speed = randomInt(3) + 1
					t.Length = randomInt(12) + 5
				}
			}
			os.Stdout.Sync()
		}
	}
}
