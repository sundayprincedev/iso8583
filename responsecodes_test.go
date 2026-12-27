package iso8583

import "testing"

func TestResponseCode_ValidAndRetry(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name         string
		code         ResponseCode
		wantValid    bool
		wantCanRetry bool
	}{
		{name: "approved", code: RCApproved, wantValid: true, wantCanRetry: false},
		{name: "invalid card", code: RCInvalidCard, wantValid: true, wantCanRetry: false},
		{name: "expired card", code: RCExpiredCard, wantValid: true, wantCanRetry: false},
		{name: "incorrect PIN", code: RCIncorrectPIN, wantValid: true, wantCanRetry: false},
		{name: "insufficient funds", code: RCInsufficientFunds, wantValid: true, wantCanRetry: false},
		{name: "exceeds limit", code: RCExceedsAmountLimit, wantValid: true, wantCanRetry: false},
		{name: "do not honor", code: RCDoNotHonor, wantValid: true, wantCanRetry: false},
		{name: "issuer inoperative", code: RCIssuerInoperative, wantValid: true, wantCanRetry: true},
		{name: "system malfunction", code: RCSystemMalfunction, wantValid: true, wantCanRetry: true},
		{name: "duplicate", code: RCDuplicate, wantValid: true, wantCanRetry: false},
		{name: "unknown 99", code: ResponseCode("99"), wantValid: false, wantCanRetry: false},
		{name: "empty", code: ResponseCode(""), wantValid: false, wantCanRetry: false},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			if got := tc.code.Valid(); got != tc.wantValid {
				t.Fatalf("Valid(%q) = %v, want %v", tc.code, got, tc.wantValid)
			}

			info, ok := ResponseCodeToInfo[tc.code]
			if !tc.wantValid {
				if ok {
					t.Fatalf("ResponseCodeToInfo[%q] unexpectedly present: %+v", tc.code, info)
				}
				return
			}
			if !ok {
				t.Fatalf("ResponseCodeToInfo[%q] missing for valid code", tc.code)
			}
			if info.CanRetry != tc.wantCanRetry {
				t.Fatalf("CanRetry(%q) = %v, want %v", tc.code, info.CanRetry, tc.wantCanRetry)
			}
		})
	}
}
