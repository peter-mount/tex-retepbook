package util

import (
	"crypto/md5"
	"math"
	"math/rand"
)

var (
	uidSeq uint32
)

func init() {
	// Initialise uidSeq to a random value
	uidSeq = rand.Uint32()
}

// GenID generates a pseudo random id for use in html links
//
// Based loosely from my weather station project github.com/peter-mount/piweather.center
//
// Here we return a pseudo random ID based on the string provided as a seed.
func GenID(s string) string {
	// MD5 of title
	b := md5.New().Sum([]byte(s))

	// Compress it from 20 to 6 or 7 bytes
	b = compress(b)

	// increment uidSeq by a random amount
	uidSeq += uint32(rand.Intn(16)) + 1

	// Now insert it into the compressed hash to make it a bit more random
	var c []byte
	c = append(c, byte(uidSeq&0xff))
	c = append(c, b[0:3]...)
	c = append(c, byte((uidSeq>>8)&0xff))
	c = append(c, b[3:5]...)
	c = append(c, byte((uidSeq>>16)&0xff))
	c = append(c, b[5:]...)
	c = append(c, byte((uidSeq>>24)&0xff))

	return string(encode(c))
}

// GenRef similar to GenID except when we need the ref to be identical for the string every time
func GenRef(s string) string {
	b := md5.New().Sum([]byte(s))
	b = compress(b)
	return string(encode(b))
}

func compress(b []byte) []byte {
	// Now compress by xor each 2 bytes into 1. do this multiple times to create a short
	// final uid that should be unique but not take up much space as this
	// will be sent on every metric update, so we don't want it to be too long.
	for len(b) > 8 {
		var c []byte
		l := len(b)
		for i := 0; i < l; i += 2 {
			if (i + 1) < l {
				c = append(c, b[i]^b[i+1])
			} else {
				c = append(c, b[i])
			}
		}
		b = c
	}
	return b
}

const (
	base    = 62
	charSet = "0123456789ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz"
)

func encode(b []byte) []byte {
	var o []byte

	l := len(b)
	for i := 0; i < l; i += 8 {
		var n uint64
		for j := 0; j < 8 && (i+j) < l; j++ {
			n <<= 8
			n |= uint64(b[i+j])
		}

		for n > 0 {
			r := int(math.Mod(float64(n), float64(base)))
			n /= base
			o = append(o, charSet[r])
		}
	}

	return o
}
