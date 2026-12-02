package updates

import (
	"bufio"
	"encoding/binary"
	"io"

	"github.com/shogo82148/androidbinary"
)

const maxZIPDirectoryBytes = 16 << 20

var le = binary.LittleEndian

// checkZIPDirectory bounds allocations before archive/zip materializes entries.
// APKs use a single disk and absolute offsets, including when a signing block
// sits before the central directory. ZIP64 is not supported by Android apksig.
func checkZIPDirectory(file io.ReaderAt, size int64) bool {
	const endSize = 22
	if size < endSize {
		return false
	}
	tail := make([]byte, min(size, endSize+65535))
	if _, err := file.ReadAt(tail, size-int64(len(tail))); err != nil {
		return false
	}
	for i := len(tail) - endSize; i >= 0; i-- {
		end := tail[i:]
		if le.Uint32(end) != 0x06054b50 {
			continue
		}
		count := int(le.Uint16(end[10:]))
		length := int64(le.Uint32(end[12:]))
		start := int64(le.Uint32(end[16:]))
		if len(end) != endSize+int(le.Uint16(end[20:])) ||
			le.Uint32(end[4:]) != 0 || int(le.Uint16(end[8:])) != count ||
			count == 0 || count > maxArchiveEntries ||
			length < int64(count)*46 || length > maxZIPDirectoryBytes ||
			start+length != size-int64(len(end)) {
			return false
		}
		// Go 1.26 also checks for a ZIP64 locator on this directory size.
		if length == 65535 {
			var locator [4]byte
			if _, err := file.ReadAt(locator[:], start+length-20); err != nil || le.Uint32(locator[:]) == 0x07064b50 {
				return false
			}
		}
		return checkZIPEntries(file, start, length, count)
	}
	return false
}

func checkZIPEntries(file io.ReaderAt, start, remaining int64, count int) bool {
	dir := bufio.NewReader(io.NewSectionReader(file, start, remaining))
	var entry [46]byte
	for range count {
		if _, err := io.ReadFull(dir, entry[:]); err != nil || le.Uint32(entry[:]) != 0x02014b50 {
			return false
		}
		compressed := int64(le.Uint32(entry[20:]))
		local := int64(le.Uint32(entry[42:]))
		nameLen := int(le.Uint16(entry[28:]))
		fields := nameLen + int(le.Uint16(entry[30:])) + int(le.Uint16(entry[32:]))
		if nameLen == 0 || int64(len(entry)+fields) > remaining ||
			le.Uint16(entry[34:]) != 0 || le.Uint32(entry[24:]) == 0xffffffff ||
			local+30+compressed > start {
			return false
		}
		if _, err := dir.Discard(fields); err != nil {
			return false
		}
		remaining -= int64(len(entry) + fields)
	}
	return remaining == 0
}

// androidbinary v1.0.6 allocates from the pool counts and string lengths before
// reading them, and serializes XML into a buffer. Bound those inputs and the
// expanded size here; the library still decodes the manifest.
func checkBinaryManifest(data []byte) bool {
	const (
		maxChunks     = 16384
		maxNamespaces = 256
		maxRender     = 8 << 20
	)
	if len(data) < 8 || le.Uint16(data) != uint16(androidbinary.ResXMLChunkType) ||
		le.Uint16(data[2:]) != 8 || uint64(le.Uint32(data[4:])) != uint64(len(data)) {
		return false
	}
	var lengths []int
	expansion, namespaces, prefixBound := 0, 0, 0
	cost := func(ref uint32) int {
		if ref == uint32(androidbinary.NilResStringPoolRef) {
			return 0
		}
		if uint64(ref) >= uint64(len(lengths)) {
			return maxRender + 1
		}
		return lengths[ref]
	}
	for rest, n := data[8:], 0; len(rest) != 0; n++ {
		if n >= maxChunks || len(rest) < 8 {
			return false
		}
		header, size := int(le.Uint16(rest[2:])), uint64(le.Uint32(rest[4:]))
		if header < 8 || size < uint64(header) || size > uint64(len(rest)) {
			return false
		}
		chunk := rest[:int(size)]
		payload := chunk[header:]
		if n == 0 && androidbinary.ChunkType(le.Uint16(chunk)) != androidbinary.ResStringPoolChunkType {
			return false
		}
		expansion += 32
		switch androidbinary.ChunkType(le.Uint16(chunk)) {
		case androidbinary.ResStringPoolChunkType:
			if n != 0 || header != 28 {
				return false
			}
			lengths = manifestStringLengths(chunk)
			if lengths == nil {
				return false
			}
		case androidbinary.ResXMLStartNamespaceType, androidbinary.ResXMLEndNamespaceType:
			namespaces++
			if header < 16 || len(payload) < 8 || namespaces > maxNamespaces {
				return false
			}
			prefixBound = max(prefixBound, cost(le.Uint32(payload)))
			expansion += prefixBound + 6*cost(le.Uint32(payload[4:]))
		case androidbinary.ResXMLStartElementType, androidbinary.ResXMLEndElementType:
			if header < 16 || len(payload) < 8 {
				return false
			}
			expansion += cost(le.Uint32(payload[4:])) + prefixBound
			if androidbinary.ChunkType(le.Uint16(chunk)) == androidbinary.ResXMLStartElementType {
				if len(payload) < 20 {
					return false
				}
				start, width, count := int(le.Uint16(payload[8:])), int(le.Uint16(payload[10:])), int(le.Uint16(payload[12:]))
				if count > 256 || start < 20 || width != 20 || start > len(payload) ||
					count > (len(payload)-start)/width || start+header > 65535 {
					return false
				}
				for i := range count {
					attr := payload[start+i*width:]
					expansion += 32 + prefixBound + cost(le.Uint32(attr[4:])) + 6*cost(le.Uint32(attr[8:]))
					if expansion > maxRender {
						return false
					}
				}
			}
		}
		if expansion > maxRender {
			return false
		}
		rest = rest[int(size):]
	}
	return len(lengths) > 0
}

func manifestStringLengths(chunk []byte) []int {
	count, styles := uint64(le.Uint32(chunk[8:])), uint64(le.Uint32(chunk[12:]))
	start, styleStart := uint64(le.Uint32(chunk[20:])), uint64(le.Uint32(chunk[24:]))
	end := uint64(len(chunk))
	if count == 0 || count > 8192 || styles > count || start < 28+4*(count+styles) || start >= end {
		return nil
	}
	if styles > 0 {
		if styleStart <= start || styleStart > end {
			return nil
		}
		for i := uint64(0); i < styles; i++ {
			offset := styleStart + uint64(le.Uint32(chunk[28+4*(count+i):]))
			if offset+8 > end {
				return nil
			}
		}
		end = styleStart
	}
	utf8 := le.Uint32(chunk[16:])&uint32(androidbinary.UTF8Flag) != 0
	lengths := make([]int, count)
	poolBytes := 0
	for i := range lengths {
		offset := start + uint64(le.Uint32(chunk[28+4*i:]))
		if offset >= end {
			return nil
		}
		length, ok := manifestStringLength(chunk[offset:end], utf8)
		poolBytes += length
		if !ok || poolBytes > 2<<20 {
			return nil
		}
		lengths[i] = length
	}
	return lengths
}

func manifestStringLength(data []byte, utf8 bool) (int, bool) {
	if utf8 {
		// Two 8-bit variable-length fields: UTF-16 units, then UTF-8 bytes.
		if len(data) == 0 {
			return 0, false
		}
		offset := 1 + int(data[0]>>7)
		if len(data) <= offset {
			return 0, false
		}
		length := int(data[offset])
		offset++
		if length >= 128 {
			if len(data) <= offset {
				return 0, false
			}
			length = (length&127)<<8 | int(data[offset])
			offset++
		}
		return length, length < len(data)-offset && data[offset+length] == 0
	}
	if len(data) < 2 {
		return 0, false
	}
	length, offset := int(le.Uint16(data)), 2
	if length >= 32768 {
		if len(data) < 4 {
			return 0, false
		}
		length = (length&32767)<<16 | int(le.Uint16(data[2:]))
		offset = 4
	}
	if length >= (len(data)-offset)/2 || le.Uint16(data[offset+2*length:]) != 0 {
		return 0, false
	}
	return 3 * length, true
}
