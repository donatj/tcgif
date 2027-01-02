package tcgif

import (
	"fmt"
	"image"
	"image/color"
	"image/gif"
	"sort"
)

type coord struct {
	X, Y int
}

type colorCount struct {
	C      color.Color
	Coords []coord
}

type colorCountList []colorCount

func (p colorCountList) Len() int           { return len(p) }
func (p colorCountList) Less(i, j int) bool { return len(p[i].Coords) < len(p[j].Coords) }
func (p colorCountList) Swap(i, j int)      { p[i], p[j] = p[j], p[i] }

// GIFMaker is a struct used to create a "Truecolor GIF" from an image
type GIFMaker struct {
	frameDelay int
	finalDelay int
	loopCount int

	frameLimit uint

	backfill bool
	popsort  bool
}

// Option is a function passed to NewGIFMaker to modify the behavior of GIFMaker
type Option func(*GIFMaker) error

// WithFrameDelay sets the delay for each frame in the GIF in 100ths of a second
// excluding the final frame which is determined by WithFinalDelay
func WithFrameDelay(delay int) Option {
	return func(g *GIFMaker) error {
		g.frameDelay = delay
		return nil
	}
}

// WithFinalDelay sets the delay for the final frame of the GIF
// in 100ths of a second - default is 300
func WithFinalDelay(delay int) Option {
	return func(g *GIFMaker) error {
		g.finalDelay = delay
		return nil
	}
}

// WithLoopCount sets the number of times the GIF loops
// -1 makes it loop forever
func WithLoopCount(count int) Option {
	return func(g *GIFMaker) error {
		g.loopCount = count
		return nil
	}
}

// WithFrameLimit sets the maximum number of frames to be included in the GIF
func WithFrameLimit(limit uint) Option {
	return func(g *GIFMaker) error {
		g.frameLimit = limit
		return nil
	}
}

// WithBackfill sets whether the GIF will be backfilled preemptively with the
// closest color in the palette.
func WithBackfill(backfill bool) Option {
	return func(g *GIFMaker) error {
		g.backfill = backfill
		return nil
	}
}

// WithPopularitySort sets whether the total palette is sorted by popularity
//
// Disabling this option will result in the palette being sorted by the order
// in which the colors were found to the image. This can improve performance
// but may result in a less visually pleasing GIF
func WithPopularitySort(popsort bool) Option {
	return func(g *GIFMaker) error {
		g.popsort = popsort
		return nil
	}
}

// NewGIFMaker creates a new GIFMaker with the specified options.
// It returns an error if an option is invalid.
func NewGIFMaker(opts ...Option) (*GIFMaker, error) {
	gm := &GIFMaker{
		frameDelay: 2,
		finalDelay: 300,
		loopCount: -1,
		
		frameLimit: 0,
		backfill:   true,
		popsort:    true,
	}

	for _, opt := range opts {
		if err := opt(gm); err != nil {
			return nil, err
		}
	}

	return gm, nil
}

// MakeGIF creates a "Truecolor GIF" from the given image using the given options
func (gm *GIFMaker) MakeGIF(img image.Image) (*gif.GIF, error) {
	b := img.Bounds()
	colormap := make(map[color.Color][]coord)

	for y := 0; y <= b.Max.Y; y++ {
		for x := 0; x <= b.Max.X; x++ {
			c := img.At(x, y)
			colormap[c] = append(colormap[c], coord{x, y})
		}
	}

	colorhisto := make(colorCountList, 0)
	for c, e := range colormap {
		colorhisto = append(colorhisto, colorCount{c, e})
	}

	if gm.popsort {
		sort.Sort(sort.Reverse(colorhisto))
	}

	seglen := (len(colorhisto) / 254) + 1
	segments := make([]colorCountList, seglen)

	x := 0
	for _, xxx := range colorhisto {
		n := x / 254 //integer division
		segments[n] = append(segments[n], xxx)

		x++
	}

	limitSeglen := seglen
	if gm.frameLimit != 0 && int(gm.frameLimit) < limitSeglen {
		limitSeglen = int(gm.frameLimit)
	}
	
	// Disallow loop counts greater than 65535 or less than -1, otherwise it will silently overflow/underflow
	if gm.loopCount > 65535 || gm.loopCount < -1 {
		return nil, fmt.Errorf("tcgif: loop count of %d isn't within the required range of -1 to 65535 (inclusive)", gm.loopCount)
	}

	// Swap -1 and 0 so users actually specify the number of times it loops instead of using the counterintuitive method image/gif expects: https://pkg.go.dev/image/gif#GIF
	fixedLoopCount := gm.loopCount
	if fixedLoopCount < 1 {
		fixedLoopCount = -fixedLoopCount - 1
	}

	g := &gif.GIF{
		LoopCount: fixedLoopCount,
	}
	for i := 0; i < limitSeglen; i++ {
		pimg := image.NewPaletted(b, color.Palette{})
		// Add trasparency first so it's used as the matte color
		pimg.Palette = append(pimg.Palette, color.Transparent)
		g.Image = append(g.Image, pimg)

		for _, ch := range segments[i] {
			pimg.Palette = append(pimg.Palette, ch.C)
			ind := pimg.Palette.Index(ch.C)

			for _, ccoord := range ch.Coords {
				pimg.SetColorIndex(ccoord.X, ccoord.Y, uint8(ind))
			}
		}

		if gm.backfill {
			for j := i + 1; j < seglen; j++ {
				for _, ch := range segments[j] {
					// Find the closest color, skipping the transparent entry at index 0.
					// Add 1 to get its index in the full palette.
					ind := pimg.Palette[1:].Index(ch.C) + 1

					for _, ccoord := range ch.Coords {
						pimg.SetColorIndex(ccoord.X, ccoord.Y, uint8(ind))
					}
				}
			}
		}
	}

	g.Delay = make([]int, len(g.Image))
	for i := range g.Delay {
		g.Delay[i] = gm.frameDelay
	}

	g.Delay[len(g.Delay)-1] = gm.finalDelay

	return g, nil
}
