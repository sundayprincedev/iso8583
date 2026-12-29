package codec

import (
	"testing"

	"github.com/sundayprincedev/iso8583"
)

func TestFieldToCodeHasFieldInfo(t *testing.T) {
	for field, code := range FieldToCode {
		if _, ok := CodeToFieldInfo[code]; !ok {
			t.Errorf("field %v maps to code %q, which is missing from CodeToFieldInfo", field, code)
		}
	}
}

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
