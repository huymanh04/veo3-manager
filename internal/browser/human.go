package browser

import (
	"math"
	"math/rand"
	"time"

	"github.com/go-rod/rod"
	"github.com/go-rod/rod/lib/proto"
)

// HumanClick simulates a human-like click: move mouse gradually to target, then click.
func HumanClick(page *rod.Page, targetX, targetY float64) {
	// Tạo random starting point
	startX := targetX + float64(rand.Intn(200)-100)
	startY := targetY + float64(rand.Intn(100)-50)

	// Di chuyển mouse qua nhiều điểm (Bezier curve giả)
	steps := 8 + rand.Intn(5)
	for i := 0; i <= steps; i++ {
		t := float64(i) / float64(steps)
		// Ease-in-out curve
		t = t * t * (3 - 2*t)
		x := startX + (targetX-startX)*t + float64(rand.Intn(3)-1)
		y := startY + (targetY-startY)*t + float64(rand.Intn(3)-1)

		proto.InputDispatchMouseEvent{
			Type: proto.InputDispatchMouseEventTypeMouseMoved,
			X:    x,
			Y:    y,
		}.Call(page)
		time.Sleep(time.Duration(15+rand.Intn(25)) * time.Millisecond)
	}

	// Đợi random nhỏ trước khi click
	time.Sleep(time.Duration(50+rand.Intn(100)) * time.Millisecond)

	// Mouse down
	proto.InputDispatchMouseEvent{
		Type:       proto.InputDispatchMouseEventTypeMousePressed,
		X:          targetX,
		Y:          targetY,
		Button:     proto.InputMouseButtonLeft,
		ClickCount: 1,
	}.Call(page)

	// Hold random time
	time.Sleep(time.Duration(30+rand.Intn(70)) * time.Millisecond)

	// Mouse up
	proto.InputDispatchMouseEvent{
		Type:       proto.InputDispatchMouseEventTypeMouseReleased,
		X:          targetX,
		Y:          targetY,
		Button:     proto.InputMouseButtonLeft,
		ClickCount: 1,
	}.Call(page)
}

// HumanClickElement clicks an element with human-like mouse movement.
func HumanClickElement(page *rod.Page, el *rod.Element) error {
	box, err := el.Shape()
	if err != nil || box == nil || len(box.Quads) == 0 {
		// Fallback to normal click
		return el.Click(proto.InputMouseButtonLeft, 1)
	}

	// Tính center + random offset nhỏ
	q := box.Quads[0]
	centerX := (q[0] + q[2]) / 2
	centerY := (q[1] + q[5]) / 2
	w := q[2] - q[0]
	h := q[5] - q[1]

	// Random offset within element (không click chính giữa — giống người thật)
	offsetX := (rand.Float64() - 0.5) * w * 0.5
	offsetY := (rand.Float64() - 0.5) * h * 0.5

	HumanClick(page, centerX+offsetX, centerY+offsetY)
	return nil
}

// HumanType types text with random delays between characters (like a real human).
func HumanType(page *rod.Page, text string) {
	for _, ch := range text {
		proto.InputDispatchKeyEvent{
			Type: proto.InputDispatchKeyEventTypeChar,
			Text: string(ch),
		}.Call(page)
		// Random delay: fast typer ~30-80ms per char
		time.Sleep(time.Duration(30+rand.Intn(50)) * time.Millisecond)
	}
}

// RandomDelay waits a random duration between min and max milliseconds.
func RandomDelay(minMs, maxMs int) {
	ms := minMs + rand.Intn(maxMs-minMs)
	time.Sleep(time.Duration(ms) * time.Millisecond)
}

func init() {
	// Suppress unused import
	_ = math.Pi
}
