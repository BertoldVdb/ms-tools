package main

import (
	"fmt"
)

type JPEGQuality struct {
	Quality int  `arg help:"JPEG quality (1-100)."`
	FPS     int  `optional default:"60" help:"Frame rate of the stream, used to check the limit."`
	Force   bool `optional help:"Ignore the quality limit of the chip."`
}

func (j JPEGQuality) Run(c *Context) error {
	max := c.hal.JPEGMaxQuality(j.FPS)
	if !j.Force && max > 0 && j.Quality > max {
		return fmt.Errorf("Quality %d corrupts the stream on %s at %d fps (max %d), use --force to override", j.Quality, c.hal.GetDeviceType(), j.FPS, max)
	}

	if err := c.hal.JPEGSetQuality(j.Quality); err != nil {
		return err
	}

	fmt.Println("JPEG quality set to", j.Quality, "until the stream restarts.")
	return nil
}
