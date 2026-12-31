package tcgif

import (
	"fmt"
	"image"
	"image/color"
	"image/gif"
	"sort"
)

// MaxColorsPerFrame is the number of colors available after reserving one palette entry for transparency.
const MaxColorsPerFrame = 255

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

	frameLimit     uint
	colorsPerFrame *uint // nil uses MaxColorsPerFrame.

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
// -1 plays once, 0 loops forever, and positive values specify the number of repeats.
func WithLoopCount(count int) Option {
	return func(g *GIFMaker) error {
		// Disallow loop counts greater than 65535 or less than -1, otherwise it will silently overflow/underflow
		if count > 65535 || count < -1 {
			return fmt.Errorf("tcgif: loop count of %d isn't within the required range of -1 to 65535 (inclusive)", count)
		}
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

// WithColorsPerFrame limits the number of new colors each frame adds.
// The default is 255. NewGIFMaker returns an error if n is outside [1, 255].
// Low values can produce many frames and large GIFs.
// Generating them can use a lot of memory.
func WithColorsPerFrame(n uint) Option {
	return func(g *GIFMaker) error {
		if n < 1 || n > MaxColorsPerFrame {
			return fmt.Errorf("tcgif: colors per frame must be between 1 and %d, got %d", MaxColorsPerFrame, n)
		}
		g.colorsPerFrame = &n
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
		loopCount: 0,
		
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

// MakeGIF creates a "Truecolor GIF" from the given image using the given options.
// Each frame has the same dimensions as img and starts at (0, 0).
func (gm *GIFMaker) MakeGIF(img image.Image) (*gif.GIF, error) {
	colorsPerFrame := MaxColorsPerFrame
	if gm.colorsPerFrame != nil {
		colorsPerFrame = int(*gm.colorsPerFrame)
	}

	src := img.Bounds()
	b := src.Sub(src.Min)
	colormap := make(map[color.Color][]coord)

	for y := 0; y < b.Max.Y; y++ {
		for x := 0; x < b.Max.X; x++ {
			c := img.At(x+src.Min.X, y+src.Min.Y)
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

	var segments []colorCountList
	for len(colorhisto) > colorsPerFrame {
		segments = append(segments, colorhisto[:colorsPerFrame])
		colorhisto = colorhisto[colorsPerFrame:]
	}
	segments = append(segments, colorhisto)

	frameCount := len(segments)
	if gm.frameLimit != 0 && gm.frameLimit < uint(frameCount) {
		frameCount = int(gm.frameLimit)
	}

	g := &gif.GIF{
		LoopCount: gm.loopCount,
	}
	for i := 0; i < frameCount; i++ {
		// Add transparency first so it is used as the matte color.
		pimg := image.NewPaletted(b, color.Palette{color.Transparent})
		g.Image = append(g.Image, pimg)

		for _, ch := range segments[i] {
			pimg.Palette = append(pimg.Palette, ch.C)
			ind := pimg.Palette.Index(ch.C)

			for _, ccoord := range ch.Coords {
				pimg.SetColorIndex(ccoord.X, ccoord.Y, uint8(ind))
			}
		}

		if gm.backfill {
			for _, segment := range segments[i+1:] {
				for _, ch := range segment {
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
