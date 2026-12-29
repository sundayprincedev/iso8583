package codec

import (
	"testing"
)

func TestFieldToCodeHasFieldInfo(t *testing.T) {
	for field, code := range FieldToCode {
		if _, ok := CodeToFieldInfo[code]; !ok {
			t.Errorf("field %v maps to code %q, which is missing from CodeToFieldInfo", field, code)
		}
	}
}
