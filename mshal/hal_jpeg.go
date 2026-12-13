package mshal

/* The ROM loads IJG quality 75 tables at stream start by writing 0 to 0xF526 and then 128 bytes
   to 0xF527. Doing the same while streaming changes the encoder and the JPEG header. The layout
   is luma[64] (zigzag), 1, chroma[0..62]: this is how the tables are stored in ROM. */

var jpegZigZag = [64]int{
	0, 1, 8, 16, 9, 2, 3, 10, 17, 24, 32, 25, 18, 11, 4, 5, 12, 19, 26, 33, 40, 48, 41, 34, 27, 20, 13, 6, 7, 14, 21, 28,
	35, 42, 49, 56, 57, 50, 43, 36, 29, 22, 15, 23, 30, 37, 44, 51, 58, 59, 52, 45, 38, 31, 39, 46, 53, 60, 61, 54, 47, 55, 62, 63,
}

var jpegLuma = [64]int{
	16, 11, 10, 16, 24, 40, 51, 61, 12, 12, 14, 19, 26, 58, 60, 55, 14, 13, 16, 24, 40, 57, 69, 56, 14, 17, 22, 29, 51, 87, 80, 62,
	18, 22, 37, 56, 68, 109, 103, 77, 24, 35, 55, 64, 81, 104, 113, 92, 49, 64, 78, 87, 103, 121, 120, 101, 72, 92, 95, 98, 112, 100, 103, 99,
}

var jpegChroma = [64]int{
	17, 18, 24, 47, 99, 99, 99, 99, 18, 21, 26, 66, 99, 99, 99, 99, 24, 26, 56, 99, 99, 99, 99, 99, 47, 66, 99, 99, 99, 99, 99, 99,
	99, 99, 99, 99, 99, 99, 99, 99, 99, 99, 99, 99, 99, 99, 99, 99, 99, 99, 99, 99, 99, 99, 99, 99, 99, 99, 99, 99, 99, 99, 99, 99,
}

func jpegTable(base *[64]int, quality int) []byte {
	scale := 200 - 2*quality
	if quality < 50 {
		scale = 5000 / quality
	}

	out := make([]byte, 64)
	for i := range out {
		v := (base[jpegZigZag[i]]*scale + 50) / 100
		if v < 1 {
			v = 1
		} else if v > 255 {
			v = 255
		}
		out[i] = byte(v)
	}
	return out
}

func JPEGQuantTables(quality int) ([]byte, error) {
	if quality < 1 || quality > 100 {
		return nil, ErrorInvalidQuality
	}

	tables := append(jpegTable(&jpegLuma, quality), 1)
	return append(tables, jpegTable(&jpegChroma, quality)[:63]...), nil
}

func (h *HAL) JPEGMaxQuality(fps int) int {
	/* Measured at 720p. Above this the MS2109S garbles frames (luma DC quantizer of 1)
	   and the MS2109 overflows its ~256KB frame buffer. */
	if h.deviceType != 2109 {
		return 0
	}
	if h.deviceTypeExtra == 0xd7 {
		return 95
	}
	if fps > 30 {
		return 80
	}
	return 88
}

func (h *HAL) JPEGSetQuality(quality int) error {
	if h.deviceType != 2109 {
		return ErrorMissingFunction
	}

	tables, err := JPEGQuantTables(quality)
	if err != nil {
		return err
	}

	xdata := h.MemoryRegionGet(MemoryRegionRAM)
	if err := WriteByte(xdata, 0xF526, 0); err != nil {
		return err
	}
	for _, v := range tables {
		if err := WriteByte(xdata, 0xF527, v); err != nil {
			return err
		}
	}
	return nil
}
