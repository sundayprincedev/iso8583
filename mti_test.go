package iso8583

import (
	"bytes"
	"strings"
	"testing"
)

type MTIBytes []byte

func TestMTI_Validate(t *testing.T) {
	tests := []struct {
		name        string
		mti         *MTI
		wantErr     bool
		errContains string
	}{
		{
			name:        "nil mti",
			mti:         nil,
			wantErr:     true,
			errContains: "empty mti",
		},
		{
			name:        "empty mti",
			mti:         &MTI{},
			wantErr:     true,
			errContains: "incomplete mti",
		},
		{
			name:        "incomplete mti",
			mti:         &MTI{Version: "", Class: "", Function: FunctionRequest, Origin: OriginAcquirer},
			wantErr:     true,
			errContains: "incomplete mti",
		},
		{
			name: "valid financial request",
			mti:  &MTI{Version: Version1987, Class: ClassFinancial, Function: FunctionRequest, Origin: OriginAcquirer},
		},
		{
			name:        "invalid version",
			mti:         &MTI{Version: "9", Class: ClassFinancial, Function: FunctionRequest, Origin: OriginAcquirer},
			wantErr:     true,
			errContains: "unknown message version",
		},
		{
			name:        "invalid origin",
			mti:         &MTI{Version: Version1987, Class: ClassFinancial, Function: FunctionRequest, Origin: "9"},
			wantErr:     true,
			errContains: "unknown message origin",
		},
		{
			name:        "invalid class",
			mti:         &MTI{Version: Version1987, Class: "9", Function: FunctionRequest, Origin: OriginAcquirer},
			wantErr:     true,
			errContains: "unknown message class",
		},
		{
			name:        "invalid function",
			mti:         &MTI{Version: Version1987, Class: ClassFinancial, Function: "9", Origin: OriginAcquirer},
			wantErr:     true,
			errContains: "unknown message function",
		},
		{
			name:        "all digits valid but unsupported combination",
			mti:         &MTI{Version: Version1987, Class: ClassAuthorization, Function: FunctionRequest, Origin: OriginOthers},
			wantErr:     true,
			errContains: "unsupported MTI combination",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			err := tc.mti.Validate()
			if tc.wantErr {
				if err == nil {
					t.Fatalf("Validate() error = nil, want error containing %q", tc.errContains)
				}
				if tc.errContains != "" && !strings.Contains(err.Error(), tc.errContains) {
					t.Fatalf("Validate() error = %q, want substring %q", err.Error(), tc.errContains)
				}
				return
			}
			if err != nil {
				t.Fatalf("Validate() unexpected error: %v", err)
			}
		})
	}
}

func TestMTI_RequestResponse(t *testing.T) {
	tests := []struct {
		name        string
		mti         *MTI
		want        ApprovedResponseMTI
		wantError   bool
		errContains string
	}{
		{
			name: "request",
			mti: &MTI{
				Version:  Version1987,
				Class:    ClassFinancial,
				Function: FunctionRequest,
				Origin:   OriginAcquirer,
			},
			want: MTI0210,
		},
		{
			name: "repeat",
			mti: &MTI{
				Version:  Version1987,
				Class:    ClassFinancial,
				Function: FunctionRequest,
				Origin:   OriginAcquirerRepeat,
			},
			want: MTI0210,
		},
		{
			name: "advice",
			mti: &MTI{
				Version:  Version1987,
				Class:    ClassFinancial,
				Function: FunctionAdvice,
				Origin:   OriginAcquirer,
			},
			want: MTI0230,
		},
		{
			name: "refused response",
			mti: &MTI{
				Version:  Version1987,
				Class:    ClassAuthorization,
				Function: FunctionResponse,
				Origin:   OriginAcquirer,
			},
			wantError:   true,
			errContains: "unsupported MTI combination",
		},
		{
			name:        "nil mti",
			mti:         nil,
			wantError:   true,
			errContains: "empty mti",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			got, err := tc.mti.RequestResponse()
			if tc.wantError {
				if err == nil {
					t.Fatalf("RequestResponse() error = nil, want error containing %q", tc.errContains)
				}
				if tc.errContains != "" && !strings.Contains(err.Error(), tc.errContains) {
					t.Fatalf("RequestResponse() error = %q, want substring %q", err.Error(), tc.errContains)
				}
				return
			}

			if err != nil {
				t.Fatalf("RequestResponse() unexpected error: %v", err)
			}
			if got != tc.want {
				t.Fatalf("RequestResponse() = %q, want %q", got, tc.want)
			}
		})
	}
}

func TestMTIFromInbound(t *testing.T) {
	tests := []struct {
		name      string
		inbound   []byte
		want      MTI
		wantError bool
	}{
		{
			name:    "valid reversal repeat 0401",
			inbound: []byte{0x04, 0x01, 0xF2, 0x3C},
			want: MTI{
				Version:  Version1987,
				Class:    ClassReversal,
				Function: FunctionRequest,
				Origin:   OriginAcquirerRepeat,
			},
		},
		{
			name:    "valid reversal advice 0420",
			inbound: []byte{0x04, 0x20},
			want: MTI{
				Version:  Version1987,
				Class:    ClassReversal,
				Function: FunctionAdvice,
				Origin:   OriginAcquirer,
			},
		},
		{
			name:    "valid financial request 0200",
			inbound: []byte{0x02, 0x00},
			want: MTI{
				Version:  Version1987,
				Class:    ClassFinancial,
				Function: FunctionRequest,
				Origin:   OriginAcquirer,
			},
		},
		{
			name:      "empty input",
			inbound:   []byte{},
			wantError: true,
		},
		{
			name:      "truncated single byte",
			inbound:   []byte{0x04},
			wantError: true,
		},
		{
			name:      "invalid high nibble hex digit",
			inbound:   []byte{0xA0, 0x00},
			wantError: true,
		},
		{
			name:      "invalid low nibble hex digit",
			inbound:   []byte{0x04, 0x0F},
			wantError: true,
		},
		{
			name:      "unsupported MTI combination",
			inbound:   []byte{0x03, 0x00},
			wantError: true,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := MTIFromInbound(tc.inbound)
			if tc.wantError {
				if err == nil {
					t.Fatalf("expected error, got %+v", got)
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if *got != tc.want {
				t.Fatalf("got %+v, want %+v", *got, tc.want)
			}
		})
	}
}

func TestMTIToByte(t *testing.T) {
	tests := []struct {
		name    string
		mti     *MTI
		want    []byte
		wantErr bool
	}{
		{
			name: "reversal response 0410",
			mti: &MTI{
				Version:  "0",
				Class:    "4",
				Function: "1",
				Origin:   "0",
			},
			want: []byte{0x04, 0x10},
		},
		{
			name: "reversal repeat request 0401",
			mti: &MTI{
				Version:  "0",
				Class:    "4",
				Function: "0",
				Origin:   "1",
			},
			want: []byte{0x04, 0x01},
		},
		{
			name: "short mti 041 rejected",
			mti: &MTI{
				Version:  "0",
				Class:    "4",
				Function: "1",
				Origin:   "",
			},
			wantErr: true,
		},
		{
			name: "non-digit mti 04A0 rejected",
			mti: &MTI{
				Version:  "0",
				Class:    "4",
				Function: "A",
				Origin:   "0",
			},
			wantErr: true,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := MTIToByte(tc.mti)
			if tc.wantErr {
				if err == nil {
					t.Fatalf("MTIToByte(%+v) = %x, want error", tc.mti, got)
				}
				return
			}
			if err != nil {
				t.Fatalf("MTIToByte(%+v) unexpected error: %v", tc.mti, err)
			}
			if !bytes.Equal(got, tc.want) {
				t.Fatalf("MTIToByte(%+v) = %x, want %x", tc.mti, got, tc.want)
			}
		})
	}
}
