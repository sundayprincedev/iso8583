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
		if flengthtype == StaticFieldLength && count != 0 {
			return "", fmt.Errorf("invalid count")
		}
		returnString = string(bytes)
		return returnString, nil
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

func ValueToBytes(f iso8583.Field, v string) ([]byte, error) {
	if v == "" {
		return nil, fmt.Errorf("empty value")
	}

	ftc, ftcOk := FieldToCode[f]
	if !ftcOk {
		return nil, fmt.Errorf("invalid field")
	}

	fInfo, fInfoOk := CodeToFieldInfo[ftc]
	if !fInfoOk {
		return nil, fmt.Errorf("field info not found")
	}

	if err := validateValueLength(f, fInfo, len(v)); err != nil {
		return nil, err
	}

	ftype := fInfo.FieldType
	var count int16
	fieldBytes := make([]byte, 0)
	switch ftype {
	case Digits:
		if fInfo.FieldLengthType == DynamicFieldLength && fInfo.FieldLengthNumberType == LLLVar {
			stringLength := len(v)
			count = int16(stringLength)
			if count < 0 || count > 99 {
				return nil, fmt.Errorf("LLVar length out of range: %d", count)
			}
			bcdLen := byte((count/10)<<4 | (count % 10))
			fieldBytes = append(fieldBytes, 0x00, bcdLen)
			count = 0
		} else if fInfo.FieldLengthType == DynamicFieldLength && fInfo.FieldLengthNumberType == LLVar {
			stringLength := len(v)
			count = int16(stringLength)
			if count < 0 || count > 99 {
				return nil, fmt.Errorf("LLVar length out of range: %d", count)
			}
			bcdLen := byte((count/10)<<4 | (count % 10))
			fieldBytes = append(fieldBytes, bcdLen)
			count = 0
		}
		s := v
		if len(s)%2 != 0 {
			s = "0" + s
		}

		for i := 0; i < len(s); i += 2 {
			ch, ch2 := s[i], s[i+1]
			if ch < '0' || ch > '9' {
				return nil, fmt.Errorf("invalid digit %q at index %d", ch, i)
			}
			if ch2 < '0' || ch2 > '9' {
				return nil, fmt.Errorf("invalid digit %q at index %d", ch2, i+1)
			}
			fieldBytes = append(fieldBytes, ((ch-'0')<<4)|(ch2-'0'))
		}
	case Text:
		for i := 0; i < len(v); i++ {
			ch := v[i]
			isValidText := isAlphaNumericASCII(ch)
			if !isValidText {
				return nil, fmt.Errorf("invalid text string")
			}
			fieldBytes = append(fieldBytes, ch)
		}
	case TextAndSymbols:
		for i := 0; i < len(v); i++ {
			ch := v[i]
			if ch < ' ' || ch > '~' {
				return nil, fmt.Errorf("invalid ans byte 0x%X at index %d", ch, i)
			}
			fieldBytes = append(fieldBytes, ch)
		}
	case RawBits:
		for i := 0; i < len(v); i++ {
			ch := v[i]
			fieldBytes = append(fieldBytes, ch)
		}
	default:
		return nil, fmt.Errorf("unsupported field type %v for field %d", ftype, f)
	}

	return fieldBytes, nil
}

func validateValueLength(f iso8583.Field, fInfo FieldInfo, valueLen int) error {
	maxLen := int(fInfo.FieldLengthNumber)
	if maxLen <= 0 {
		return fmt.Errorf("invalid configured length %d for field %d", maxLen, f)
	}

	if fInfo.FieldType == RawBits {
		if maxLen%8 != 0 {
			return fmt.Errorf("field %d bit length %d is not byte-aligned", f, maxLen)
		}
		maxLen /= 8
	}

	switch fInfo.FieldLengthType {
	case StaticFieldLength:
		if valueLen != maxLen {
			return fmt.Errorf("field %d static length mismatch: got %d, want %d", f, valueLen, maxLen)
		}
	case DynamicFieldLength:
		if valueLen > maxLen {
			return fmt.Errorf("field %d exceeds max length: got %d, max %d", f, valueLen, maxLen)
		}
	default:
		return fmt.Errorf("unsupported length type %v for field %d", fInfo.FieldLengthType, f)
	}

	return nil
}
