package codec

import (
	"bytes"
	"maps"
	"strings"
	"testing"

	"github.com/sundayprincedev/iso8583"
)

func TestReaderFinger(t *testing.T) {
	inbound36 := []byte{
		0x04, 0x01, 0xF2, 0x3C, 0x00, 0x00, 0x08, 0xC0, 0x80, 0x00, 0x00, 0x00, 0x00, 0x40, 0x00, 0x00,
		0x00, 0x00, 0x16, 0x41, 0x11, 0x11, 0x11, 0x11, 0x11, 0x11, 0x11, 0x00, 0x00, 0x00, 0x00, 0x00,
		0x00, 0x50, 0x00, 0x00,
	}

	full109 := []byte{
		0x04, 0x01, 0xF2, 0x3C, 0x00, 0x00, 0x08, 0xC0, 0x80, 0x00, 0x00, 0x00, 0x00, 0x40, 0x00, 0x00,
		0x00, 0x00, 0x16, 0x41, 0x11, 0x11, 0x11, 0x11, 0x11, 0x11, 0x11, 0x00, 0x00, 0x00, 0x00, 0x00,
		0x00, 0x50, 0x00, 0x00, 0x12, 0x28, 0x10, 0x37, 0x34, 0x00, 0x01, 0x23, 0x11, 0x37, 0x34, 0x12,
		0x28, 0x29, 0x12, 0x36, 0x33, 0x36, 0x32, 0x31, 0x30, 0x30, 0x30, 0x30, 0x31, 0x32, 0x33, 0x4C,
		0x41, 0x47, 0x30, 0x30, 0x30, 0x34, 0x32, 0x4D, 0x45, 0x52, 0x43, 0x48, 0x41, 0x4E, 0x54, 0x30,
		0x30, 0x30, 0x30, 0x30, 0x30, 0x31, 0x05, 0x66, 0x01, 0x00, 0x00, 0x01, 0x22, 0x12, 0x28, 0x10,
		0x37, 0x00, 0x00, 0x00, 0x01, 0x23, 0x45, 0x60, 0x00, 0x00, 0x00, 0x00, 0x00,
	}

	fullPlusOne := append(bytes.Clone(full109), 0x00)

	emptySecondRow := []byte{
		0x01, 0x00, 0xB0, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00,
		0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x50, 0x00, 0x00,
	}

	wantFull109 := map[iso8583.Field]string{
		2:  "4111111111111111",
		3:  "000000",
		4:  "000000500000",
		7:  "1228103734",
		11: "000123",
		12: "113734",
		13: "1228",
		14: "2912",
		37: "636210000123",
		41: "LAG00042",
		42: "MERCHANT0000001",
		49: "566",
		90: "010000012212281037000000012345600000000000",
	}

	tests := []struct {
		name       string
		dump       []byte
		wantErr    string
		wantFields map[iso8583.Field]string
	}{
		{
			name:       "Full, 109 bytes",
			dump:       full109,
			wantFields: wantFull109,
		},
		{
			name:    "Old, 36 bytes",
			dump:    inbound36,
			wantErr: "truncated field 7",
		},
		{
			name:    "Full plus one byte",
			dump:    fullPlusOne,
			wantErr: "extra nibbles found",
		},
		{
			name: "Empty second row",
			dump: emptySecondRow,
			wantFields: map[iso8583.Field]string{
				4: "000000500000",
			},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := ReaderFinger(tc.dump)

			if tc.wantErr != "" {
				if err == nil {
					t.Fatalf("expected error containing %q, got nil (result: %v)", tc.wantErr, got)
				}
				if !strings.Contains(err.Error(), tc.wantErr) {
					t.Fatalf("expected error containing %q, got %q", tc.wantErr, err.Error())
				}
				return
			}

			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}

			if tc.name == "Full, 109 bytes" && len(got) != len(tc.wantFields) {
				t.Fatalf("field count = %d, want %d (%v)", len(got), len(tc.wantFields), got)
			}

			for field, wantVal := range tc.wantFields {
				gotVal, ok := got[field]
				if !ok {
					t.Fatalf("missing field %d in result %v", field, got)
				}
				if gotVal != wantVal {
					t.Fatalf("field %d = %q, want %q", field, gotVal, wantVal)
				}
			}

			if tc.name == "Full, 109 bytes" && !maps.Equal(got, tc.wantFields) {
				t.Fatalf("unexpected field map: got %v, want %v", got, tc.wantFields)
			}
		})
	}
}

func TestBitmapToByte_FieldsAndSubset(t *testing.T) {
	t.Run("fields 3 and 4", func(t *testing.T) {
		b := iso8583.NewBitmap()
		if err := b.Set(FieldProcessingCode); err != nil {
			t.Fatalf("set field 3: %v", err)
		}
		if err := b.Set(FieldAmount); err != nil {
			t.Fatalf("set field 4: %v", err)
		}

		got, err := iso8583.BitmapToByte(b)
		if err != nil {
			t.Fatalf("BitmapToByte failed: %v", err)
		}

		want := []byte{0x30, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00}
		if !bytes.Equal(got, want) {
			t.Fatalf("got %x, want %x", got, want)
		}
	})

	t.Run("13-field subset", func(t *testing.T) {
		fields := []iso8583.Field{
			FieldPAN,
			FieldProcessingCode,
			FieldAmount,
			FieldTransmissionDate,
			FieldSTAN,
			FieldLocalTime,
			FieldLocalDate,
			FieldExpiryDate,
			FieldRRN,
			FieldTerminalID,
			FieldMerchantID,
			FieldCurrencyCode,
			FieldOriginalDataElement,
		}

		b := iso8583.NewBitmap()
		for _, f := range fields {
			if err := b.Set(f); err != nil {
				t.Fatalf("set field %d: %v", f, err)
			}
		}

		got, err := iso8583.BitmapToByte(b)
		if err != nil {
			t.Fatalf("BitmapToByte failed: %v", err)
		}

		want := []byte{
			0xF2, 0x3C, 0x00, 0x00, 0x08, 0xC0, 0x80, 0x00,
			0x00, 0x00, 0x00, 0x40, 0x00, 0x00, 0x00, 0x00,
		}
		if !bytes.Equal(got, want) {
			t.Fatalf("got %x, want %x", got, want)
		}
	})
}

func TestISOBuilder_109RoundTrip(t *testing.T) {
	var raw109 []byte
	raw109 = []byte{
		0x04, 0x01, 0xF2, 0x3C, 0x00, 0x00, 0x08, 0xC0, 0x80, 0x00, 0x00, 0x00, 0x00, 0x40, 0x00, 0x00,
		0x00, 0x00, 0x16, 0x41, 0x11, 0x11, 0x11, 0x11, 0x11, 0x11, 0x11, 0x00, 0x00, 0x00, 0x00, 0x00,
		0x00, 0x50, 0x00, 0x00, 0x12, 0x28, 0x10, 0x37, 0x34, 0x00, 0x01, 0x23, 0x11, 0x37, 0x34, 0x12,
		0x28, 0x29, 0x12, 0x36, 0x33, 0x36, 0x32, 0x31, 0x30, 0x30, 0x30, 0x30, 0x31, 0x32, 0x33, 0x4C,
		0x41, 0x47, 0x30, 0x30, 0x30, 0x34, 0x32, 0x4D, 0x45, 0x52, 0x43, 0x48, 0x41, 0x4E, 0x54, 0x30,
		0x30, 0x30, 0x30, 0x30, 0x30, 0x31, 0x05, 0x66, 0x01, 0x00, 0x00, 0x01, 0x22, 0x12, 0x28, 0x10,
		0x37, 0x00, 0x00, 0x00, 0x01, 0x23, 0x45, 0x60, 0x00, 0x00, 0x00, 0x00, 0x00,
	}
	if len(raw109) != 109 {
		t.Fatalf("invalid 109-byte fixture length: got %d", len(raw109))
	}

	mti, err := iso8583.MTIFromInbound(raw109[:2])
	if err != nil {
		t.Fatalf("MTIFromInbound failed: %v", err)
	}

	parsed, err := ReaderFinger(raw109)
	if err != nil {
		t.Fatalf("ReaderFinger failed: %v", err)
	}

	rebuilt, err := ISOBuilder(mti, parsed)
	if err != nil {
		t.Fatalf("ISOBuilder failed: %v", err)
	}

	if !bytes.Equal(rebuilt, raw109) {
		t.Fatalf("round-trip mismatch: got %x, want %x", rebuilt, raw109)
	}
}

func TestISOBuilder_0410WithField39ReadsBack14Fields(t *testing.T) {
	fvmap := FingerResultType{
		FieldPAN:                 "4111111111111111",
		FieldProcessingCode:      "000000",
		FieldAmount:              "000000001000",
		FieldTransmissionDate:    "0101110300",
		FieldSTAN:                "000001",
		FieldLocalTime:           "110300",
		FieldLocalDate:           "0101",
		FieldExpiryDate:          "2812",
		FieldRRN:                 "000000000001",
		FieldResponseCode:        "00",
		FieldTerminalID:          "TERM0001",
		FieldMerchantID:          "MERCH0000000001",
		FieldCurrencyCode:        "566",
		FieldOriginalDataElement: "020000000101011103000000000000000000000000",
	}

	mti0410 := &iso8583.MTI{
		Version:  iso8583.Version1987,
		Class:    iso8583.ClassReversal,
		Function: iso8583.FunctionResponse,
		Origin:   iso8583.OriginAcquirer,
	}

	built, err := ISOBuilder(mti0410, fvmap)
	if err != nil {
		t.Fatalf("ISOBuilder failed: %v", err)
	}

	if !bytes.Equal(built[:2], []byte{0x04, 0x10}) {
		t.Fatalf("got MTI bytes %x, want 0410", built[:2])
	}

	gotFields, err := ReaderFinger(built)
	if err != nil {
		t.Fatalf("ReaderFinger failed: %v", err)
	}

	if !maps.Equal(gotFields, fvmap) {
		t.Fatalf("fields mismatch: got %v, want %v", gotFields, fvmap)
	}
}

func TestISOBuilder_EmptyMapReturnsError(t *testing.T) {
	mti := &iso8583.MTI{
		Version:  iso8583.Version1987,
		Class:    iso8583.ClassReversal,
		Function: iso8583.FunctionResponse,
		Origin:   iso8583.OriginAcquirer,
	}

	if _, err := ISOBuilder(mti, FingerResultType{}); err == nil {
		t.Fatal("expected error for empty map, got nil")
	}
}
