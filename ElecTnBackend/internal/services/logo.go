package services

import (
	"bytes"
	"encoding/binary"
	"image"
	_ "image/jpeg"
	_ "image/png"
)

const (
	// MaxCandidacyLogoSize keeps the base64 JSON body well below the 1 MB
	// request limit enforced by the HTTP server.
	MaxCandidacyLogoSize = 256 * 1024
	// MaxCandidacyLogoDimension rejects decompression bombs: a tiny file can
	// otherwise announce a huge canvas.
	MaxCandidacyLogoDimension = 2048
)

var (
	pngSignature  = []byte{0x89, 'P', 'N', 'G', '\r', '\n', 0x1a, '\n'}
	jpegSignature = []byte{0xff, 0xd8, 0xff}
	webpRIFF      = []byte{'R', 'I', 'F', 'F'}
	webpWEBP      = []byte{'W', 'E', 'B', 'P'}
)

// ValidateCandidacyLogo checks the real bytes of an uploaded image and returns
// the content type to store. The browser-supplied content type is ignored: an
// SVG renamed to .png must not be served as an image.
func ValidateCandidacyLogo(data []byte) (string, error) {
	if len(data) == 0 {
		return "", ErrCandidacyLogoInvalid
	}
	if len(data) > MaxCandidacyLogoSize {
		return "", ErrCandidacyLogoTooLarge
	}

	switch {
	case bytes.HasPrefix(data, pngSignature):
		width, height, err := imageDimensions(data)
		if err != nil || width > MaxCandidacyLogoDimension || height > MaxCandidacyLogoDimension {
			return "", ErrCandidacyLogoInvalid
		}
		return "image/png", nil
	case bytes.HasPrefix(data, jpegSignature):
		width, height, err := imageDimensions(data)
		if err != nil || width > MaxCandidacyLogoDimension || height > MaxCandidacyLogoDimension {
			return "", ErrCandidacyLogoInvalid
		}
		return "image/jpeg", nil
	case bytes.HasPrefix(data, webpRIFF) && len(data) >= 16 && bytes.Equal(data[8:12], webpWEBP):
		width, height, err := webpDimensions(data)
		if err != nil || width > MaxCandidacyLogoDimension || height > MaxCandidacyLogoDimension {
			return "", ErrCandidacyLogoInvalid
		}
		return "image/webp", nil
	default:
		return "", ErrCandidacyLogoInvalid
	}
}

func imageDimensions(data []byte) (int, int, error) {
	config, _, err := image.DecodeConfig(bytes.NewReader(data))
	if err != nil {
		return 0, 0, err
	}
	return config.Width, config.Height, nil
}

// webpDimensions parses the three WebP variants without pulling a new
// dependency. VP8 is lossy, VP8L lossless and VP8X an extended canvas.
func webpDimensions(data []byte) (int, int, error) {
	if len(data) < 30 {
		return 0, 0, ErrCandidacyLogoInvalid
	}

	switch string(data[12:16]) {
	case "VP8 ":
		if !bytes.Equal(data[23:26], []byte{0x9d, 0x01, 0x2a}) {
			return 0, 0, ErrCandidacyLogoInvalid
		}
		width := int(binary.LittleEndian.Uint16(data[26:28]) & 0x3fff)
		height := int(binary.LittleEndian.Uint16(data[28:30]) & 0x3fff)
		return width, height, nil
	case "VP8L":
		if data[20] != 0x2f {
			return 0, 0, ErrCandidacyLogoInvalid
		}
		bits := binary.LittleEndian.Uint32(data[21:25])
		width := int(bits&0x3fff) + 1
		height := int((bits>>14)&0x3fff) + 1
		return width, height, nil
	case "VP8X":
		width := int(uint32(data[24])|uint32(data[25])<<8|uint32(data[26])<<16) + 1
		height := int(uint32(data[27])|uint32(data[28])<<8|uint32(data[29])<<16) + 1
		return width, height, nil
	default:
		return 0, 0, ErrCandidacyLogoInvalid
	}
}
