package picture

import (
	"bytes"
	"encoding/base64"
	"encoding/binary"
	"errors"
	"image"
	"image/color"
	"image/draw"
	"image/jpeg"
	"image/png"
	"testing"
)

var (
	red   = color.RGBA{R: 255, A: 255}
	green = color.RGBA{G: 255, A: 255}
	blue  = color.RGBA{B: 255, A: 255}
	white = color.RGBA{R: 255, G: 255, B: 255, A: 255}
)

func quadrants(size int) *image.RGBA {
	img := image.NewRGBA(image.Rect(0, 0, size, size))
	for i, c := range []color.RGBA{red, green, blue, white} {
		corner := image.Pt(i%2*size/2, i/2*size/2)
		draw.Draw(img, image.Rectangle{Min: corner, Max: corner.Add(image.Pt(size/2, size/2))}, image.NewUniform(c), image.Point{}, draw.Src)
	}
	return img
}

func encodeJPEG(t *testing.T, img image.Image, exif []byte) []byte {
	t.Helper()
	var buf bytes.Buffer
	if err := jpeg.Encode(&buf, img, &jpeg.Options{Quality: 95}); err != nil {
		t.Fatal(err)
	}
	data := buf.Bytes()
	if exif == nil {
		return data
	}
	segment := binary.BigEndian.AppendUint16([]byte{0xFF, 0xE1}, uint16(len(exif)+2))
	return append(append([]byte{0xFF, 0xD8}, append(segment, exif...)...), data[2:]...)
}

func exifOrientation(order binary.AppendByteOrder, mark string, orientation uint16) []byte {
	b := []byte("Exif\x00\x00" + mark)
	b = order.AppendUint16(b, 42)
	b = order.AppendUint32(b, 8)
	b = order.AppendUint16(b, 2)
	b = append(b, make([]byte, 12)...)
	b = order.AppendUint16(b, orientationTag)
	b = order.AppendUint16(b, 3)
	b = order.AppendUint32(b, 1)
	b = order.AppendUint16(b, orientation)
	return append(b, "\x00\x00\x00\x00\x00\x00GPS-SECRET"...)
}

func corners(t *testing.T, data []byte) [4]string {
	t.Helper()
	img, err := jpeg.Decode(bytes.NewReader(data))
	if err != nil {
		t.Fatal(err)
	}
	if img.Bounds().Dx() != Size || img.Bounds().Dy() != Size {
		t.Fatalf("size = %v, want %dx%d", img.Bounds(), Size, Size)
	}
	var got [4]string
	for i := range got {
		r, g, b, _ := img.At(Size/4+i%2*Size/2, Size/4+i/2*Size/2).RGBA()
		switch high := [3]bool{r > 0x8000, g > 0x8000, b > 0x8000}; high {
		case [3]bool{true, false, false}:
			got[i] = "red"
		case [3]bool{false, true, false}:
			got[i] = "green"
		case [3]bool{false, false, true}:
			got[i] = "blue"
		case [3]bool{true, true, true}:
			got[i] = "white"
		}
	}
	return got
}

func TestResizeFollowsOrientation(t *testing.T) {
	want := map[uint16][4]string{
		1: {"red", "green", "blue", "white"},
		2: {"green", "red", "white", "blue"},
		3: {"white", "blue", "green", "red"},
		4: {"blue", "white", "red", "green"},
		5: {"red", "blue", "green", "white"},
		6: {"blue", "red", "white", "green"},
		7: {"white", "green", "blue", "red"},
		8: {"green", "white", "red", "blue"},
		9: {"red", "green", "blue", "white"},
	}
	for orientation, corner := range want {
		for mark, order := range map[string]binary.AppendByteOrder{"II": binary.LittleEndian, "MM": binary.BigEndian} {
			out, err := Resize(encodeJPEG(t, quadrants(64), exifOrientation(order, mark, orientation)))
			if err != nil {
				t.Fatal(err)
			}
			if got := corners(t, out); got != corner {
				t.Errorf("orientation %d %s: got %v, want %v", orientation, mark, got, corner)
			}
			if bytes.Contains(out, []byte("GPS-SECRET")) || bytes.Contains(out, []byte("Exif")) {
				t.Errorf("orientation %d %s: metadata was kept", orientation, mark)
			}
		}
	}
}

func TestResizeKeepsTheWholeImage(t *testing.T) {
	for _, tc := range []struct {
		width, height int
		want          [4]string
	}{
		{300, 100, [4]string{"red", "green", "red", "green"}},
		{100, 300, [4]string{"red", "red", "green", "green"}},
	} {
		img := image.NewRGBA(image.Rect(0, 0, tc.width, tc.height))
		for i, c := range []color.RGBA{red, blue, green} {
			third := image.Rect(i*tc.width/3, 0, (i+1)*tc.width/3, tc.height)
			if tc.height > tc.width {
				third = image.Rect(0, i*tc.height/3, tc.width, (i+1)*tc.height/3)
			}
			draw.Draw(img, third, image.NewUniform(c), image.Point{}, draw.Src)
		}
		out, err := Resize(encodeJPEG(t, img, nil))
		if err != nil {
			t.Fatal(err)
		}
		if got := corners(t, out); got != tc.want {
			t.Errorf("%dx%d: got %v, want %v", tc.width, tc.height, got, tc.want)
		}
	}
}

func TestResizeFormats(t *testing.T) {
	var transparent bytes.Buffer
	if err := png.Encode(&transparent, image.NewNRGBA(image.Rect(0, 0, 20, 20))); err != nil {
		t.Fatal(err)
	}
	out, err := Resize(transparent.Bytes())
	if err != nil {
		t.Fatal(err)
	}
	if got := corners(t, out); got != [4]string{"white", "white", "white", "white"} {
		t.Errorf("transparent PNG became %v", got)
	}

	webp, err := base64.StdEncoding.DecodeString("UklGRhoAAABXRUJQVlA4TA0AAAAvAAAAEAcQERGIiP4HAA==")
	if err != nil {
		t.Fatal(err)
	}
	if out, err = Resize(webp); err != nil {
		t.Fatalf("WebP: %v", err)
	}
	corners(t, out)
}

func TestResizeRejects(t *testing.T) {
	var huge bytes.Buffer
	if err := png.Encode(&huge, image.NewPaletted(image.Rect(0, 0, 5001, 5000), color.Palette{white})); err != nil {
		t.Fatal(err)
	}
	if _, err := Resize(huge.Bytes()); !errors.Is(err, ErrTooLarge) {
		t.Errorf("huge image: %v, want ErrTooLarge", err)
	}

	photo := encodeJPEG(t, quadrants(64), exifOrientation(binary.LittleEndian, "II", 6))
	for name, data := range map[string][]byte{
		"empty": nil,
		"text":  []byte("not an image"),
		"gif":   []byte("GIF89a\x01\x00\x01\x00\x00\x00\x00;"),
		"svg":   []byte("<svg xmlns='http://www.w3.org/2000/svg'><script>alert(1)</script></svg>"),
	} {
		if _, err := Resize(data); !errors.Is(err, ErrUnsupported) {
			t.Errorf("%s: %v, want ErrUnsupported", name, err)
		}
	}
	for n := range photo {
		if n < 200 || n%50 == 0 {
			_, _ = Resize(photo[:n])
			jpegOrientation(photo[:n])
		}
	}
	for n := range 60 {
		tiffOrientation(photo[12:][:n])
	}
}
