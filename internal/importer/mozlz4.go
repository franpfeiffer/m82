package importer

import (
	"bytes"
	"encoding/binary"
	"errors"
)

var mozMagic = []byte("mozLz40\x00")

var errLZ4 = errors.New("corrupt mozlz4 data")

func DecodeMozLZ4(b []byte) ([]byte, error) {
	if !bytes.HasPrefix(b, mozMagic) || len(b) < 12 {
		return nil, errors.New("not a mozlz4 file")
	}
	size := binary.LittleEndian.Uint32(b[8:12])
	if size > 512<<20 {
		return nil, errLZ4
	}
	return decodeBlock(b[12:], int(size))
}

func decodeBlock(src []byte, size int) ([]byte, error) {
	dst := make([]byte, 0, min(size, 4*len(src)+64))
	length := func(i int, n int) (int, int, error) {
		if n != 15 {
			return n, i, nil
		}
		for {
			if i >= len(src) {
				return 0, i, errLZ4
			}
			b := src[i]
			i++
			n += int(b)
			if b != 255 {
				return n, i, nil
			}
		}
	}
	i := 0
	for i < len(src) {
		token := src[i]
		i++
		lit, j, err := length(i, int(token>>4))
		if err != nil {
			return nil, err
		}
		i = j
		if i+lit > len(src) {
			return nil, errLZ4
		}
		dst = append(dst, src[i:i+lit]...)
		i += lit
		if i == len(src) {
			break
		}
		if i+2 > len(src) {
			return nil, errLZ4
		}
		offset := int(src[i]) | int(src[i+1])<<8
		i += 2
		match, j, err := length(i, int(token&15))
		if err != nil {
			return nil, err
		}
		i = j
		match += 4
		start := len(dst) - offset
		if offset == 0 || start < 0 || len(dst)+match > size {
			return nil, errLZ4
		}
		for k := 0; k < match; k++ {
			dst = append(dst, dst[start+k])
		}
	}
	if len(dst) != size {
		return nil, errLZ4
	}
	return dst, nil
}
