# tcgif

[![CI](https://github.com/donatj/tcgif/actions/workflows/ci.yml/badge.svg)](https://github.com/donatj/tcgif/actions/workflows/ci.yml)
[![Go Reference](https://pkg.go.dev/badge/github.com/donatj/tcgif.svg)](https://pkg.go.dev/github.com/donatj/tcgif)

Truecolor GIFs, up to 255 colors at a time.

## Why?

Just for kicks. I saw a similar demo years ago and wondered how hard it would be to reproduce.

I've managed to turn the perfectly good JPEG below into a GIF nearly 80 times its size.

## How?

A GIF palette holds up to 256 colors. The trick is that each *frame* can have its own palette.

`tcgif` reserves one entry for transparency. That leaves room for 255 new colors per frame.

Once a pixel is right, `tcgif` leaves that spot transparent in later frames. The color shows through.

Do that enough times and you can get all 16,777,216 RGB colors into a single GIF.

By default, `tcgif` draws the most common colors first. It fills in the rest with the closest colors in the current palette. That's *backfill*.

## todo

- Keep the old backfill color if it's closer to the original than the new one.

## Samples

The default is 255 colors per frame. To try 16, run `tcgif -colors-per-frame 16 orig.jpg`. In Go, use `tcgif.WithColorsPerFrame(16)`.

| Description                                                                 | Image                                                                                                              |
|-----------------------------------------------------------------------------|--------------------------------------------------------------------------------------------------------------------|
| No backfill, unsorted <br> `tcgif -backfill=false -sort=false orig.jpg`     | ![Lenna, No Backfill, No Sort](https://raw.githubusercontent.com/donatj/tcgif/images/sample_nobackfill_nosort.gif) |
| No backfill, most common colors first <br> `tcgif -backfill=false orig.jpg` | ![Lenna, No Backfill](https://raw.githubusercontent.com/donatj/tcgif/images/sample_nobackfill.gif)                 |
| Backfilled (default) <br> `tcgif orig.jpg`                                  | ![Lenna, Backfilled](https://raw.githubusercontent.com/donatj/tcgif/images/sample_backfill.gif)                    |
| Original                                                                    | ![Original](https://raw.githubusercontent.com/donatj/tcgif/images/orig.jpg)                                        |
