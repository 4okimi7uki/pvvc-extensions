// pvvc-donut は、上面にピンクのアイシングとカラースプレーがのったドーナツを端末で回す隠しコマンド。
//
//	pvvc extension install 4okimi7uki/pvvc-extensions/donut
//	pvvc donut              # 3 軸でぐるぐる転がる。Ctrl-C で止まる
//	pvvc donut --tilt 55    # アイシングを手前に向けたまま回る
//	pvvc donut --once       # 1 コマだけ（パイプ先でも同じ）
//
// トーラスの表面をなめて z バッファで手前の点だけを残し、光の当たり具合で文字と明るさを決める
// （端末で回すドーナツの定番の方法）。そこに、表面の場所ごとの色（生地・アイシング・スプレー）を足している。
package main

import (
	"bufio"
	"flag"
	"fmt"
	"math"
	"os"
	"os/signal"
	"syscall"
	"time"

	"golang.org/x/term"
)

const (
	tubeRadius  = 1.0 // 生地の太さ
	ringRadius  = 2.0 // 穴の中心から生地の中心まで
	viewerDist  = 5.0 // 視点からドーナツまでの距離
	thetaStep   = 0.035
	phiStep     = 0.012
	cellAspect  = 0.5 // 端末の文字は縦長なので、縦方向を詰める
	luminance   = ".,-~:;=!*#$@"
	sprinkleMod = 97 // この値を法にしたハッシュが小さい場所にスプレーを置く
)

type rgb struct{ r, g, b float64 }

var (
	dough     = rgb{214, 152, 92}
	doughDark = rgb{170, 108, 58}
	icing     = rgb{255, 128, 182}
	sprinkles = []rgb{
		{255, 255, 255},
		{255, 221, 64},
		{90, 200, 250},
		{120, 220, 120},
		{180, 120, 255},
	}
)

// surfaceColor はドーナツの表面の色。theta は生地の断面の角度、phi は穴の周りの角度。
// トーラスの軸は y 方向なので、sin(theta) が大きいほど上面。
func surfaceColor(theta, phi float64) rgb {
	st := math.Sin(theta)

	// アイシングの境目。上面だけを覆い、ところどころ下に垂れる（垂れの先ほど細い）。
	drip := math.Pow(math.Max(0, math.Sin(5*phi+0.7)), 3) + 0.6*math.Pow(math.Max(0, math.Sin(7*phi+2.3)), 4)
	edge := 0.35 - 0.45*drip
	if st < edge {
		// 生地。上面に近いほど焼き色が明るい。
		return mix(doughDark, dough, (st+1)/2)
	}

	// スプレーは表面を格子に区切って、格子ごとに決める（回っても位置が変わらない）。
	ti := int(theta / (2 * math.Pi) * 48)
	pi := int(phi / (2 * math.Pi) * 150)
	if h := hash(ti, pi); st > edge+0.12 && h%sprinkleMod < 4 {
		return sprinkles[h%uint32(len(sprinkles))]
	}
	return icing
}

func hash(a, b int) uint32 {
	h := uint32(a)*73856093 ^ uint32(b)*19349663
	h ^= h >> 13
	h *= 0x5bd1e995
	h ^= h >> 15
	return h
}

func mix(a, b rgb, t float64) rgb {
	t = math.Max(0, math.Min(1, t))
	return rgb{a.r + (b.r-a.r)*t, a.g + (b.g-a.g)*t, a.b + (b.b-a.b)*t}
}

func (c rgb) scale(k float64) rgb { return rgb{c.r * k, c.g * k, c.b * k} }

type cell struct {
	ch  byte
	col rgb
}

// render は回転角 (a, b) のドーナツを w x h の文字に描く。
// spin はドーナツ自身の軸まわりの回転（アイシングとスプレーの模様だけが流れる）。
func render(a, b, spin float64, w, h int) [][]cell {
	screen := make([][]cell, h)
	zbuf := make([][]float64, h)
	for y := range screen {
		screen[y] = make([]cell, w)
		zbuf[y] = make([]float64, w)
		for x := range screen[y] {
			screen[y][x].ch = ' '
		}
	}

	// ドーナツが画面の高さに収まる倍率。
	k1 := float64(h) * viewerDist * 3 / (8 * (tubeRadius + ringRadius)) / cellAspect
	k1 = math.Min(k1, float64(w)*viewerDist*3/(8*(tubeRadius+ringRadius)))

	cosA, sinA := math.Cos(a), math.Sin(a)
	cosB, sinB := math.Cos(b), math.Sin(b)

	for theta := 0.0; theta < 2*math.Pi; theta += thetaStep {
		ct, st := math.Cos(theta), math.Sin(theta)
		for phi := 0.0; phi < 2*math.Pi; phi += phiStep {
			cp, sp := math.Cos(phi), math.Sin(phi)

			cx := ringRadius + tubeRadius*ct
			cy := tubeRadius * st

			// y 軸周りに phi、x 軸周りに a、z 軸周りに b 回す。
			x := cx*(cosB*cp+sinA*sinB*sp) - cy*cosA*sinB
			y := cx*(sinB*cp-sinA*cosB*sp) + cy*cosA*cosB
			z := viewerDist + cosA*cx*sp + cy*sinA
			ooz := 1 / z

			xp := int(float64(w)/2 + k1*ooz*x)
			yp := int(float64(h)/2 - k1*ooz*y*cellAspect)
			if xp < 0 || xp >= w || yp < 0 || yp >= h {
				continue
			}

			// 光は手前上から。-√2 〜 √2 の範囲になる。
			l := cp*ct*sinB - cosA*ct*sp - sinA*st + cosB*(cosA*st-ct*sinA*sp)
			if l <= 0 || ooz <= zbuf[yp][xp] {
				continue
			}
			zbuf[yp][xp] = ooz

			lum := l / math.Sqrt2
			idx := int(lum * float64(len(luminance)-1))
			col := surfaceColor(theta, math.Mod(phi+spin, 2*math.Pi)).scale(0.35 + 0.65*lum)
			screen[yp][xp] = cell{ch: luminance[idx], col: col}
		}
	}
	return screen
}

// write は 1 コマを書く。color なら 24 ビットカラーの ANSI エスケープを付ける。
func write(w *bufio.Writer, screen [][]cell, color bool) {
	var last rgb
	first := true
	for _, row := range screen {
		for _, c := range row {
			if color && c.ch != ' ' && (first || c.col != last) {
				fmt.Fprintf(w, "\x1b[38;2;%d;%d;%dm", int(c.col.r), int(c.col.g), int(c.col.b))
				last, first = c.col, false
			}
			_ = w.WriteByte(c.ch)
		}
		if color {
			_, _ = w.WriteString("\x1b[0m")
			first = true
		}
		_ = w.WriteByte('\n')
	}
}

func main() {
	var (
		once     = flag.Bool("once", false, "draw a single frame and exit")
		noColor  = flag.Bool("no-color", false, "draw without colors")
		duration = flag.Duration("duration", 0, "stop after this duration (e.g. 10s); 0 runs until Ctrl-C")
		speed    = flag.Float64("speed", 1, "rotation speed")
		tilt     = flag.Float64("tilt", 55, "keep the icing facing you at this tilt instead of tumbling (0 = side view, 90 = facing you)")
	)
	flag.Parse()

	// --tilt を指定しなければ、複数の軸でぐるぐる転がる。
	tumble := true
	flag.Visit(func(f *flag.Flag) {
		if f.Name == "tilt" {
			tumble = false
		}
	})

	stdoutTTY := term.IsTerminal(int(os.Stdout.Fd()))
	color := !*noColor && os.Getenv("NO_COLOR") == ""

	w, h := 80, 24
	if stdoutTTY {
		if cols, rows, err := term.GetSize(int(os.Stdout.Fd())); err == nil {
			w, h = cols, rows-1
		}
	}
	// 横に広すぎる端末でも、ドーナツが横長に伸びないよう幅を抑える。
	w = min(w, int(float64(h)/cellAspect*1.25))

	out := bufio.NewWriter(os.Stdout)
	defer func() { _ = out.Flush() }()

	// tumble: 前後（a）・画面内（b）・ドーナツ自身の軸（spin）の 3 軸で回し続ける。
	// 速さの比を割り切れない値にして、同じ姿勢がなかなか繰り返されないようにしている。
	// --tilt: 上面（アイシング側）を手前に向けたまま、少しだけ首を振らせる。
	// a が負のとき上面がこちらを向き、-π/2 で真正面になる。
	base := -*tilt * math.Pi / 180
	pose := func(t float64) (a, b, spin float64) {
		if tumble {
			return -0.9 + t*1.2, t * 0.55, t * 0.9
		}
		return base + 0.2*math.Sin(t*0.7), 0.3 * math.Sin(t*0.45), t * 0.9
	}

	if *once || !stdoutTTY {
		a, b, spin := pose(1.2)
		write(out, render(a, b, spin, w, h), color)
		return
	}

	stop := make(chan os.Signal, 1)
	signal.Notify(stop, os.Interrupt, syscall.SIGTERM)

	// カーソルを隠して、終わったら必ず戻す。
	_, _ = out.WriteString("\x1b[?25l\x1b[2J")
	defer func() { _, _ = out.WriteString("\x1b[0m\x1b[?25h\n") }()

	var deadline <-chan time.Time
	if *duration > 0 {
		deadline = time.After(*duration)
	}
	tick := time.NewTicker(time.Second / 30)
	defer tick.Stop()

	start := time.Now()
	for {
		select {
		case <-stop:
			return
		case <-deadline:
			return
		case <-tick.C:
		}
		a, b, spin := pose(time.Since(start).Seconds() * *speed)
		_, _ = out.WriteString("\x1b[H")
		write(out, render(a, b, spin, w, h), color)
		_ = out.Flush()
	}
}
