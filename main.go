package main

import (
	"image/color"
	"log"
	"math"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/ebitenutil"
)

type Point struct{ x, y float64 }

type Game struct {
	points         []Point
	index          int
	tick           int
	framesPerPoint int
	pointSize      float64
}

func NewGame() *Game {
	var pts []Point
	for t := 0.0; t < 2*math.Pi; t += 0.02 {
		x := 16 * math.Pow(math.Sin(t), 3)
		y := 13*math.Cos(t) - 5*math.Cos(2*t) - 2*math.Cos(3*t) - math.Cos(4*t)
		pts = append(pts, Point{x, -y})
	}
	return &Game{
		points:         pts,
		framesPerPoint: 2,
		pointSize:      2.8,
	}
}

func (g *Game) Update() error {
	g.tick++
	if g.tick%g.framesPerPoint == 0 && g.index < len(g.points)-1 {
		g.index++
	}
	return nil
}

func (g *Game) Draw(screen *ebiten.Image) {
	screen.Fill(color.RGBA{10, 10, 10, 255})

	w, h := screen.Size()
	total := len(g.points)

	for i := 0; i < g.index; i++ {
		fx := float64(w)/2 + g.points[i].x*10
		fy := float64(h)/2 + g.points[i].y*10

		t := float64(i) / float64(total-1)
		r := 255
		gg := int(math.Round(t * 105))
		b := int(math.Round(t * 180))

		clr := color.RGBA{uint8(r), uint8(gg), uint8(b), 255}
		ebitenutil.DrawRect(screen, fx-g.pointSize/2, fy-g.pointSize/2, g.pointSize, g.pointSize, clr)
	}

	if g.index >= len(g.points)-1 {
		msg := "Anisa Nasywahasna"

		charWidth := 7.0
		scale := 2.5
		textWidth := float64(len(msg)) * charWidth * scale

		x := float64(w)/2 - textWidth/2
		y := float64(h)/2 + 180

		tmp := ebiten.NewImage(int(textWidth/scale)+10, 60)
		ebitenutil.DebugPrint(tmp, msg)

		op := &ebiten.DrawImageOptions{}
		op.GeoM.Scale(scale, scale)
		op.GeoM.Translate(x, y)
		screen.DrawImage(tmp, op)
	}
}

func (g *Game) Layout(outsideWidth, outsideHeight int) (int, int) {
	return 600, 600
}

func main() {
	ebiten.SetWindowSize(600, 600)
	ebiten.SetWindowTitle("❤️ Drawing Heart for Anisa")
	if err := ebiten.RunGame(NewGame()); err != nil {
		log.Fatal(err)
	}
}
