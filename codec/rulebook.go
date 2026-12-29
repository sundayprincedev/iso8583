package codec

import (
	"fmt"

	"github.com/sundayprincedev/iso8583"
)

type FieldLengthType string

const (
	StaticFieldLength  FieldLengthType = "static"
	DynamicFieldLength FieldLengthType = "dynamic"
)

type FieldLengthNumber int16
type FieldLengthNumberType string

const (
	LLVar  FieldLengthNumberType = ".."
	LLLVar FieldLengthNumberType = "..."
)

type FieldType string

const (
	Digits         FieldType = "n"
	Text           FieldType = "an"
	TextAndSymbols FieldType = "ans"
	RawBits        FieldType = "b"
)

type FieldInfo struct {
	FieldType
	FieldLengthType
	FieldLengthNumberType
	FieldLengthNumber
}

type CodeName string

const (
	CodeN19LLVar CodeName = "n..19"
	CodeN6       CodeName = "n6"
	CodeN12      CodeName = "n12"
	CodeN10      CodeName = "n10"
	CodeN4       CodeName = "n4"
	CodeN3       CodeName = "n3"
	CodeN42      CodeName = "n42"
	CodeAN12     CodeName = "an12"
	CodeAN6      CodeName = "an6"
	CodeAN2      CodeName = "an2"
	CodeANS8     CodeName = "ans8"
	CodeANS15    CodeName = "ans15"
	CodeB64      CodeName = "b64"
)

type CodeToFieldInfoType map[CodeName]FieldInfo

var CodeToFieldInfo CodeToFieldInfoType = CodeToFieldInfoType{
	CodeN19LLVar: {
		FieldType: Digits, FieldLengthType: DynamicFieldLength, FieldLengthNumberType: LLVar, FieldLengthNumber: 19,
	},
	CodeN6: {
		FieldType: Digits, FieldLengthType: StaticFieldLength, FieldLengthNumber: 6,
	},
	CodeN12: {
		FieldType: Digits, FieldLengthType: StaticFieldLength, FieldLengthNumber: 12,
	},
	CodeN10: {
		FieldType: Digits, FieldLengthType: StaticFieldLength, FieldLengthNumber: 10,
	},
	CodeN4: {
		FieldType: Digits, FieldLengthType: StaticFieldLength, FieldLengthNumber: 4,
	},
	CodeN3: {
		FieldType: Digits, FieldLengthType: StaticFieldLength, FieldLengthNumber: 3,
	},
	CodeN42: {
		FieldType: Digits, FieldLengthType: StaticFieldLength, FieldLengthNumber: 42,
	},
	CodeAN12: {
		FieldType: Text, FieldLengthType: StaticFieldLength, FieldLengthNumber: 12,
	},
	CodeAN6: {
		FieldType: Text, FieldLengthType: StaticFieldLength, FieldLengthNumber: 6,
	},
	CodeAN2: {
		FieldType: Text, FieldLengthType: StaticFieldLength, FieldLengthNumber: 2,
	},
	CodeANS8: {
		FieldType: TextAndSymbols, FieldLengthType: StaticFieldLength, FieldLengthNumber: 8,
	},
	CodeANS15: {
		FieldType: TextAndSymbols, FieldLengthType: StaticFieldLength, FieldLengthNumber: 15,
	},
	CodeB64: {
		FieldType: RawBits, FieldLengthType: StaticFieldLength, FieldLengthNumber: 64,
	},
}

const (
	FieldPAN                 iso8583.Field = 2
	FieldProcessingCode      iso8583.Field = 3
	FieldAmount              iso8583.Field = 4
	FieldTransmissionDate    iso8583.Field = 7
	FieldSTAN                iso8583.Field = 11
	FieldLocalTime           iso8583.Field = 12
	FieldLocalDate           iso8583.Field = 13
	FieldExpiryDate          iso8583.Field = 14
	FieldMerchantCategory    iso8583.Field = 18
	FieldPOSEntryMode        iso8583.Field = 22
	FieldRRN                 iso8583.Field = 37
	FieldAuthCode            iso8583.Field = 38
	FieldResponseCode        iso8583.Field = 39
	FieldTerminalID          iso8583.Field = 41
	FieldMerchantID          iso8583.Field = 42
	FieldCurrencyCode        iso8583.Field = 49
	FieldPINBlock            iso8583.Field = 52
	FieldMAC                 iso8583.Field = 64
	FieldOriginalDataElement iso8583.Field = 90
)

var FieldToCode = map[iso8583.Field]CodeName{
	FieldPAN:                 CodeN19LLVar,
	FieldProcessingCode:      CodeN6,
	FieldAmount:              CodeN12,
	FieldTransmissionDate:    CodeN10,
	FieldSTAN:                CodeN6,
	FieldLocalTime:           CodeN6,
	FieldLocalDate:           CodeN4,
	FieldExpiryDate:          CodeN4,
	FieldMerchantCategory:    CodeN4,
	FieldPOSEntryMode:        CodeN3,
	FieldRRN:                 CodeAN12,
	FieldAuthCode:            CodeAN6,
	FieldResponseCode:        CodeAN2,
	FieldTerminalID:          CodeANS8,
	FieldMerchantID:          CodeANS15,
	FieldCurrencyCode:        CodeN3,
	FieldPINBlock:            CodeB64,
	FieldMAC:                 CodeB64,
	FieldOriginalDataElement: CodeN42,
}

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
