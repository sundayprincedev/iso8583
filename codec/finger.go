package codec

import (
	"fmt"
	"slices"

	"github.com/sundayprincedev/iso8583"
)

type FingerResultType map[iso8583.Field]string

func ReaderFinger(dump []byte) (FingerResultType, error) {
	if dump == nil {
		return nil, fmt.Errorf("empty dump")
	}

	bitmap, bitmaperr := iso8583.ByteToBitmap(dump)
	if bitmaperr != nil {
		return nil, bitmaperr
	}

	validFields, validFieldserr := bitmap.Fields()
	if validFieldserr != nil {
		return nil, validFieldserr
	}

	hasPrimary, hasSecondary := bitmap.HasBitmaps()
	var preLength int
	switch {
	case hasPrimary && hasSecondary:
		preLength = 2 + 16
	case hasPrimary:
		preLength = 2 + 8
	default:
		return nil, fmt.Errorf("missing primary bitmap")
	}

	if len(dump) <= preLength {
		return nil, fmt.Errorf("short frame")
	}

	fieldBeginOffset := dump[preLength:]

	fieldToString := make(map[iso8583.Field]string, 0)

	offset := 0
	var count int16
	for _, field := range validFields {
		fieldCode, ok := FieldToCode[field]
		if !ok {
			return nil, fmt.Errorf("invalid field")
		}
		fieldInfo, ok := CodeToFieldInfo[fieldCode]
		if !ok {
			return nil, fmt.Errorf("code info not found")
		}

		if fieldInfo.FieldLengthType == DynamicFieldLength {
			if fieldInfo.FieldLengthNumberType == LLLVar {
				if offset+1 >= len(fieldBeginOffset) {
					return nil, fmt.Errorf("truncated length for field %d", field)
				}
				b0, b1 := fieldBeginOffset[offset], fieldBeginOffset[offset+1]
				n0, n1, n2, n3 := b0>>4, b0&0x0F, b1>>4, b1&0x0F
				if n0 > 9 || n1 > 9 || n2 > 9 || n3 > 9 {
					return nil, fmt.Errorf("invalid BCD length %02X%02X for field %d", b0, b1, field)
				}
				count = int16(n0)*1000 + int16(n1)*100 + int16(n2)*10 + int16(n3)

				offset += 2
			} else {
				if offset >= len(fieldBeginOffset) {
					return nil, fmt.Errorf("truncated length for field %d", field)
				}
				rawLen := fieldBeginOffset[offset]
				hi, lo := rawLen>>4, rawLen&0x0F
				if hi > 9 || lo > 9 {
					return nil, fmt.Errorf("invalid BCD length 0x%X for field %d", rawLen, field)
				}
				count = int16(hi*10 + lo)
				offset++
			}
		}

		bytesToRead, bytestoReaderr := FieldToBytes(field, count)
		if bytestoReaderr != nil {
			return nil, bytestoReaderr
		}

		if bytesToRead < 0 || offset+int(bytesToRead) > len(fieldBeginOffset) {
			return nil, fmt.Errorf("truncated field %d", field)
		}

		fieldBytes := fieldBeginOffset[offset : offset+int(bytesToRead)]

		fieldValue, fieldValueErr := BytesToValue(field, count, fieldBytes)
		if fieldValueErr != nil {
			return nil, fieldValueErr
		}
		fieldToString[field] = fieldValue

		count = 0
		offset += int(bytesToRead)
	}

	if len(fieldBeginOffset)-offset != 0 {
		return nil, fmt.Errorf("extra nibbles found")
	}

	return fieldToString, nil
}

func ISOBuilder(mti *iso8583.MTI, fvmap FingerResultType) ([]byte, error) {
	var totalDump []byte

	if mti == nil {
		return nil, fmt.Errorf("incomplete tools needed for build")
	}
	if len(fvmap) == 0 {
		return nil, fmt.Errorf("empty map")
	}

	getMTIByte, getMTIByteErr := iso8583.MTIToByte(mti)
	if getMTIByteErr != nil {
		return nil, getMTIByteErr
	}
	if len(getMTIByte) != 2 {
		return nil, fmt.Errorf("invalid length of mti bytes")
	}
	totalDump = append(totalDump, getMTIByte...)

	b := iso8583.NewBitmap()

	keys := make([]iso8583.Field, 0, len(fvmap))

	for k := range fvmap {
		if bErr := b.Set(k); bErr != nil {
			return nil, bErr
		}
		keys = append(keys, k)
	}
	bitmapBytes, bitmapBytesErr := iso8583.BitmapToByte(b)
	if bitmapBytesErr != nil {
		return nil, bitmapBytesErr
	}
	totalDump = append(totalDump, bitmapBytes...)
	slices.Sort(keys)

	for _, k := range keys {
		v, ok := fvmap[k]
		if !ok {
			return nil, fmt.Errorf("invalid field in map")
		}
		fieldByte, fieldByteErr := ValueToBytes(k, v)
		if fieldByteErr != nil {
			return nil, fieldByteErr
		}
		totalDump = append(totalDump, fieldByte...)
	}

	return totalDump, nil
}
