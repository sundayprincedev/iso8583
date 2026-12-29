package codec

import (
	"fmt"
	"strings"

	"github.com/sundayprincedev/iso8583"
)

func FieldToBytes(field iso8583.Field, count int16) (int16, error) {
	fieldCode, ok := FieldToCode[field]
	if !ok {
		return 0, fmt.Errorf("invalid field")
	}
	fieldCodeInfo, ok := CodeToFieldInfo[fieldCode]
	if !ok {
		return 0, fmt.Errorf("code info not found")
	}
	if count < 0 || FieldLengthNumber(count) > fieldCodeInfo.FieldLengthNumber {
		return 0, fmt.Errorf("count %d exceeds max %d for field %v", count, fieldCodeInfo.FieldLengthNumber, field)
	}
	if fieldCodeInfo.FieldLengthType == DynamicFieldLength && count <= 0 {
		return 0, fmt.Errorf("dynamic field %v requires positive count, got %d", field, count)
	}

	var bytes int16
	fieldType := fieldCodeInfo.FieldType
	switch fieldType {
	case Digits:
		var length int16
		if fieldCodeInfo.FieldLengthType == StaticFieldLength && fieldCodeInfo.FieldLengthNumberType == "" {
			length = int16(fieldCodeInfo.FieldLengthNumber)
		} else if fieldCodeInfo.FieldLengthType == DynamicFieldLength &&
			(fieldCodeInfo.FieldLengthNumberType == LLVar || fieldCodeInfo.FieldLengthNumberType == LLLVar) {
			length = count
		} else {
			return 0, fmt.Errorf("unsupported digits length config for field %v", field)
		}

		bytes = (length + 1) / 2
	case Text, TextAndSymbols:
		if fieldCodeInfo.FieldLengthType == StaticFieldLength {
			bytes = int16(fieldCodeInfo.FieldLengthNumber)
		} else {
			bytes = count
		}
	case RawBits:
		if fieldCodeInfo.FieldLengthNumber%8 != 0 {
			return 0, fmt.Errorf("invalid bit length %d", fieldCodeInfo.FieldLengthNumber)
		}
		bytes = int16(fieldCodeInfo.FieldLengthNumber / 8)
	default:
		return 0, fmt.Errorf("unknown field type %q", fieldCodeInfo.FieldType)
	}

	return bytes, nil
}

func BytesToValue(field iso8583.Field, count int16, bytes []byte) (string, error) {
	var returnString string
	fieldCode, ok := FieldToCode[field]
	if !ok {
		return "", fmt.Errorf("invalid field")
	}
	fieldCodeInfo, ok := CodeToFieldInfo[fieldCode]
	if !ok {
		return "", fmt.Errorf("code info not found")
	}

	fln := fieldCodeInfo.FieldLengthNumber
	flengthtype := fieldCodeInfo.FieldLengthType
	byteLength := len(bytes)
	ftype := fieldCodeInfo.FieldType

	expectedBytes, err := FieldToBytes(field, count)
	if err != nil {
		return "", err
	}
	if byteLength != int(expectedBytes) {
		return "", fmt.Errorf("invalid byte size")
	}

	switch ftype {
	case Digits:
		var digits int16
		switch flengthtype {
		case StaticFieldLength:
			if count != 0 {
				return "", fmt.Errorf("invalid count")
			}
			digits = int16(fln)
		case DynamicFieldLength:
			digits = count
		}

		switch {
		case digits%2 == 0:
			items := make([]string, 0, byteLength)
			for i := 0; i < byteLength; i++ {
				leftDigit := bytes[i] >> 4
				rightDigit := bytes[i] & 0x0f
				if leftDigit > 9 || rightDigit > 9 {
					return "", fmt.Errorf("non-digit nibble at byte %d", i)
				}
				items = append(items, fmt.Sprintf("%X%X", leftDigit, rightDigit))
			}

			returnString = buildFromItems(items, byteLength*2)
		case digits%2 != 0:
			if byteLength == 0 {
				return "", fmt.Errorf("empty byte slice")
			}

			leftMostLeftDigit := bytes[0] >> 4
			leftMostRightDigit := bytes[0] & 0x0f
			if leftMostLeftDigit != 0 {
				return "", fmt.Errorf("invalid padding digit")
			}
			if leftMostRightDigit > 9 {
				return "", fmt.Errorf("non-digit nibble at byte 0")
			}

			items := make([]string, 0, byteLength)
			items = append(items, fmt.Sprintf("%X", leftMostRightDigit))
			for i := 1; i < byteLength; i++ {
				leftDigit := bytes[i] >> 4
				rightDigit := bytes[i] & 0x0f
				if leftDigit > 9 || rightDigit > 9 {
					return "", fmt.Errorf("non-digit nibble at byte %d", i)
				}
				items = append(items, fmt.Sprintf("%X%X", leftDigit, rightDigit))
			}

			returnString = buildFromItems(items, byteLength*2)
		}
	case Text:
		if flengthtype == StaticFieldLength && count != 0 {
			return "", fmt.Errorf("invalid count")
		}

		items := make([]string, 0, byteLength)
		for i, b := range bytes {
			if !isAlphaNumericASCII(b) {
				return "", fmt.Errorf("non-alphanumeric byte 0x%X at index %d", b, i)
			}
			items = append(items, string(b))
		}
		returnString = buildFromItems(items, byteLength)
	case TextAndSymbols:
		if flengthtype == StaticFieldLength && count != 0 {
			return "", fmt.Errorf("invalid count")
		}

		items := make([]string, 0, byteLength)
		for i, b := range bytes {
			if b < ' ' || b > '~' {
				return "", fmt.Errorf("invalid ans byte 0x%X at index %d", b, i)
			}
			items = append(items, string(b))
		}
		returnString = buildFromItems(items, byteLength)
	case RawBits:
		return "", fmt.Errorf("use as is")
	default:
		return "", fmt.Errorf("unknown field type %q", fieldCodeInfo.FieldType)
	}

	return returnString, nil
}

func buildFromItems(items []string, capacity int) string {
	var builder strings.Builder
	builder.Grow(capacity)
	for _, item := range items {
		builder.WriteString(item)
	}
	return builder.String()
}

func isAlphaNumericASCII(b byte) bool {
	return (b >= 'A' && b <= 'Z') || (b >= 'a' && b <= 'z') || (b >= '0' && b <= '9')
}

func isSymbol(b byte) bool {
	switch b {
	case ' ', '-', '/', '.', ',', ':', ';', '_', '(', ')', '+', '*', '&', '%', '$', '#', '@', '!', '?':
		return true
	default:
		return false
	}
}
