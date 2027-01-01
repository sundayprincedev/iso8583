package codec

import (
	"bytes"
	"testing"

	"github.com/sundayprincedev/iso8583"
)

func TestFieldToBytes(t *testing.T) {
	tests := []struct {
		name    string
		field   iso8583.Field
		count   int16
		want    int16
		wantErr bool
	}{
		{
			name:  "amount n12",
			field: FieldAmount,
			count: 0,
			want:  6,
		},
		{
			name:  "currency n3",
			field: FieldCurrencyCode,
			count: 0,
			want:  2,
		},
		{
			name:  "rrn an12",
			field: FieldRRN,
			count: 0,
			want:  12,
		},
		{
			name:  "pin block b64",
			field: FieldPINBlock,
			count: 0,
			want:  8,
		},
		{
			name:  "card number n..19 count 16",
			field: FieldPAN,
			count: 16,
			want:  8,
		},
		{
			name:  "card number n..19 count 15",
			field: FieldPAN,
			count: 15,
			want:  8,
		},
		{
			name:    "card number n..19 count 25 rejected",
			field:   FieldPAN,
			count:   25,
			wantErr: true,
		},
		{
			name:    "card number n..19 count 0 rejected",
			field:   FieldPAN,
			count:   0,
			wantErr: true,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := FieldToBytes(tc.field, tc.count)
			if tc.wantErr {
				if err == nil {
					t.Fatalf("FieldToBytes(%v, %d) = %d, want error", tc.field, tc.count, got)
				}
				return
			}
			if err != nil {
				t.Fatalf("FieldToBytes(%v, %d) unexpected error: %v", tc.field, tc.count, err)
			}
			if got != tc.want {
				t.Fatalf("FieldToBytes(%v, %d) = %d, want %d", tc.field, tc.count, got, tc.want)
			}
		})
	}
}

func TestBytesToValue_Digits(t *testing.T) {
	tests := []struct {
		name    string
		field   iso8583.Field
		count   int16
		bytes   []byte
		want    string
		wantErr bool
	}{
		{
			name:  "n 12 static",
			field: FieldAmount,
			count: 0,
			bytes: []byte{0x00, 0x00, 0x00, 0x50, 0x00, 0x00},
			want:  "000000500000",
		},
		{
			name:  "n 3 static odd",
			field: FieldCurrencyCode,
			count: 0,
			bytes: []byte{0x05, 0x66},
			want:  "566",
		},
		{
			name:  "n..19 dynamic odd count 15",
			field: FieldPAN,
			count: 15,
			bytes: []byte{0x03, 0x78, 0x28, 0x22, 0x46, 0x31, 0x00, 0x05},
			want:  "378282246310005",
		},
		{
			name:  "n..19 dynamic even count 16",
			field: FieldPAN,
			count: 16,
			bytes: []byte{0x41, 0x11, 0x11, 0x11, 0x11, 0x11, 0x11, 0x11},
			want:  "4111111111111111",
		},
		{
			name:    "n 3 rejects non-zero padding",
			field:   FieldCurrencyCode,
			count:   0,
			bytes:   []byte{0x15, 0x66},
			wantErr: true,
		},
		{
			name:    "n 3 rejects 3 bytes",
			field:   FieldCurrencyCode,
			count:   0,
			bytes:   []byte{0x05, 0x66, 0x00},
			wantErr: true,
		},
		{
			name:    "n 6 rejects non-digit nibble A",
			field:   FieldSTAN,
			count:   0,
			bytes:   []byte{0x00, 0x0A, 0x00},
			wantErr: true,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := BytesToValue(tc.field, tc.count, tc.bytes)
			if tc.wantErr {
				if err == nil {
					t.Fatalf("expected error, got value %q", got)
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if got != tc.want {
				t.Fatalf("got %q, want %q", got, tc.want)
			}
		})
	}
}

func TestBytesToValue_TextAndANS(t *testing.T) {
	tests := []struct {
		name    string
		field   iso8583.Field
		count   int16
		bytes   []byte
		want    string
		wantErr bool
	}{
		{
			name:  "ans 8 alphanumeric without symbol",
			field: FieldTerminalID,
			count: 0,
			bytes: []byte("LAG00042"),
			want:  "LAG00042",
		},
		{
			name:  "ans 8 with equals and single quote",
			field: FieldTerminalID,
			count: 0,
			bytes: []byte("A=B'1234"),
			want:  "A=B'1234",
		},
		{
			name:  "an 12 alphanumeric",
			field: FieldRRN,
			count: 0,
			bytes: []byte("123456789012"),
			want:  "123456789012",
		},
		{
			name:    "an 12 rejects symbol",
			field:   FieldRRN,
			count:   0,
			bytes:   []byte("123456-89012"),
			wantErr: true,
		},
		{
			name:    "ans 8 rejects non-printable byte",
			field:   FieldTerminalID,
			count:   0,
			bytes:   []byte{'L', 'A', 'G', 0x7F, '0', '0', '4', '2'},
			wantErr: true,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := BytesToValue(tc.field, tc.count, tc.bytes)
			if tc.wantErr {
				if err == nil {
					t.Fatalf("expected error, got value %q", got)
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if got != tc.want {
				t.Fatalf("got %q, want %q", got, tc.want)
			}
		})
	}
}

func TestBytesToValue_RawBits(t *testing.T) {
	pinBytes := []byte{0x12, 0x34, 0x56, 0x78, 0x9A, 0xBC, 0xDE, 0xF0}

	tests := []struct {
		name    string
		field   iso8583.Field
		count   int16
		bytes   []byte
		want    string
		wantErr bool
	}{
		{
			name:  "raw bits 8 bytes unchanged",
			field: FieldPINBlock,
			count: 0,
			bytes: pinBytes,
			want:  string(pinBytes),
		},
		{
			name:    "raw bits 7 bytes refused",
			field:   FieldPINBlock,
			count:   0,
			bytes:   pinBytes[:7],
			wantErr: true,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := BytesToValue(tc.field, tc.count, tc.bytes)
			if tc.wantErr {
				if err == nil {
					t.Fatalf("%s: expected error", tc.name)
				}
				return
			}
			if err != nil {
				t.Fatalf("%s: unexpected error: %v", tc.name, err)
			}
			if got != tc.want {
				t.Fatalf("%s: mismatch", tc.name)
			}
		})
	}
}

func TestValueToBytes(t *testing.T) {
	tests := []struct {
		name    string
		field   iso8583.Field
		value   string
		want    []byte
		wantErr bool
	}{
		{
			name:  "amount n12",
			field: FieldAmount,
			value: "000000500000",
			want:  []byte{0x00, 0x00, 0x00, 0x50, 0x00, 0x00},
		},
		{
			name:  "currency n3 left padded",
			field: FieldCurrencyCode,
			value: "566",
			want:  []byte{0x05, 0x66},
		},
		{
			name:  "pan llvar even 16 digits",
			field: FieldPAN,
			value: "4111111111111111",
			want:  []byte{0x16, 0x41, 0x11, 0x11, 0x11, 0x11, 0x11, 0x11, 0x11},
		},
		{
			name:  "pan llvar odd 15 digits",
			field: FieldPAN,
			value: "378282246310005",
			want:  []byte{0x15, 0x03, 0x78, 0x28, 0x22, 0x46, 0x31, 0x00, 0x05},
		},
		{
			name:  "terminal id ans8",
			field: FieldTerminalID,
			value: "LAG00042",
			want:  []byte{0x4C, 0x41, 0x47, 0x30, 0x30, 0x30, 0x34, 0x32},
		},
		{
			name:    "amount too short rejected",
			field:   FieldAmount,
			value:   "500000",
			wantErr: true,
		},
		{
			name:    "currency non-digit rejected",
			field:   FieldCurrencyCode,
			value:   "56A",
			wantErr: true,
		},
		{
			name:    "terminal id too short rejected",
			field:   FieldTerminalID,
			value:   "LAG",
			wantErr: true,
		},
		{
			name:    "pan over max 20 digits rejected",
			field:   FieldPAN,
			value:   "12345678901234567890",
			wantErr: true,
		},
		{
			name:    "pan empty rejected",
			field:   FieldPAN,
			value:   "",
			wantErr: true,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := ValueToBytes(tc.field, tc.value)
			if tc.wantErr {
				if err == nil {
					t.Fatalf("ValueToBytes(%v, %q) = %x, want error", tc.field, tc.value, got)
				}
				return
			}
			if err != nil {
				t.Fatalf("ValueToBytes(%v, %q) unexpected error: %v", tc.field, tc.value, err)
			}
			if !bytes.Equal(got, tc.want) {
				t.Fatalf("ValueToBytes(%v, %q) = %x, want %x", tc.field, tc.value, got, tc.want)
			}
		})
	}
}
