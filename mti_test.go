package iso8583

import (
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
