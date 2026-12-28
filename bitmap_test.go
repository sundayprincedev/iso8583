package iso8583

import (
	"encoding/binary"
	"reflect"
	"strings"
	"testing"
)

func TestBitwise_Set(t *testing.T) {
	tests := []struct {
		name          string
		field         Field
		initBitmap    func() *Bitmap
		wantPrimary   uint64
		wantSecondary uint64
		wantError     bool
		errContains   string
	}{
		{
			name:        "nil bitmap",
			field:       3,
			initBitmap:  func() *Bitmap { return nil },
			wantError:   true,
			errContains: "empty bitmap",
		},
		{
			name:  "invalid field zero",
			field: 0,
			initBitmap: func() *Bitmap {
				return &Bitmap{primary: uint64(1) << 59}
			},
			wantError:   true,
			errContains: "invalid field entered",
		},
		{
			name:  "invalid secondary field",
			field: 150,
			initBitmap: func() *Bitmap {
				return &Bitmap{
					primary:   uint64(1) << 63,
					secondary: uint64(1) << 58,
				}
			},
			wantError:   true,
			errContains: "invalid field entered",
		},
		{
			name:          "set primary field 2 lower bound",
			field:         2,
			initBitmap:    func() *Bitmap { return &Bitmap{} },
			wantPrimary:   uint64(1) << 62,
			wantSecondary: 0,
		},
		{
			name:          "set primary field 64 upper bound",
			field:         64,
			initBitmap:    func() *Bitmap { return &Bitmap{} },
			wantPrimary:   uint64(1) << 0,
			wantSecondary: 0,
		},
		{
			name:  "set primary preserves existing bits",
			field: 3,
			initBitmap: func() *Bitmap {
				return &Bitmap{primary: uint64(1) << 59}
			},
			wantPrimary:   (uint64(1) << 59) | (uint64(1) << 61),
			wantSecondary: 0,
		},
		{
			name:  "set primary is idempotent",
			field: 5,
			initBitmap: func() *Bitmap {
				return &Bitmap{primary: uint64(1) << 59}
			},
			wantPrimary:   uint64(1) << 59,
			wantSecondary: 0,
		},
		{
			name:          "set secondary field 65 enables primary bit 1",
			field:         65,
			initBitmap:    func() *Bitmap { return &Bitmap{} },
			wantPrimary:   uint64(1) << 63,
			wantSecondary: uint64(1) << 63,
		},
		{
			name:          "set secondary field 128 enables primary bit 1",
			field:         128,
			initBitmap:    func() *Bitmap { return &Bitmap{} },
			wantPrimary:   uint64(1) << 63,
			wantSecondary: uint64(1) << 0,
		},
		{
			name:  "set secondary preserves primary and secondary bits",
			field: 70,
			initBitmap: func() *Bitmap {
				return &Bitmap{
					primary:   uint64(1) << 59,
					secondary: uint64(1) << 63,
				}
			},
			wantPrimary:   (uint64(1) << 59) | (uint64(1) << 63),
			wantSecondary: (uint64(1) << 63) | (uint64(1) << 58),
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			bm := tc.initBitmap()
			err := bm.Set(tc.field)

			if tc.wantError {
				if err == nil {
					t.Fatalf("Set() error = nil, want error containing %q", tc.errContains)
				}
				if tc.errContains != "" && !strings.Contains(err.Error(), tc.errContains) {
					t.Fatalf("Set() error = %q, want substring %q", err.Error(), tc.errContains)
				}
				return
			}

			if err != nil {
				t.Fatalf("Set() unexpected error: %v", err)
			}
			if bm.primary != tc.wantPrimary {
				t.Fatalf("primary = %064b, want %064b", bm.primary, tc.wantPrimary)
			}
			if bm.secondary != tc.wantSecondary {
				t.Fatalf("secondary = %064b, want %064b", bm.secondary, tc.wantSecondary)
			}
		})
	}
}

func TestBitwise_Clear(t *testing.T) {
	tests := []struct {
		name          string
		field         Field
		initBitmap    func() *Bitmap
		wantPrimary   uint64
		wantSecondary uint64
		wantError     bool
		errContains   string
	}{
		{
			name:        "nil bitmap",
			field:       3,
			initBitmap:  func() *Bitmap { return nil },
			wantError:   true,
			errContains: "empty bitmap",
		},
		{
			name:  "invalid field zero",
			field: 0,
			initBitmap: func() *Bitmap {
				return &Bitmap{primary: uint64(1) << 59}
			},
			wantError:   true,
			errContains: "invalid field entered",
		},
		{
			name:  "invalid secondary field",
			field: 150,
			initBitmap: func() *Bitmap {
				return &Bitmap{
					primary:   uint64(1) << 63,
					secondary: uint64(1) << 58,
				}
			},
			wantError:   true,
			errContains: "invalid field entered",
		},
		{
			name:  "clear primary preserves other primary and secondary bits",
			field: 5,
			initBitmap: func() *Bitmap {
				return &Bitmap{
					primary:   (uint64(1) << 59) | (uint64(1) << 61) | (uint64(1) << 63),
					secondary: uint64(1) << 58,
				}
			},
			wantPrimary:   (uint64(1) << 61) | (uint64(1) << 63),
			wantSecondary: uint64(1) << 58,
		},
		{
			name:  "clear primary is idempotent",
			field: 2,
			initBitmap: func() *Bitmap {
				return &Bitmap{primary: uint64(1) << 59}
			},
			wantPrimary:   uint64(1) << 59,
			wantSecondary: 0,
		},
		{
			name:  "clear secondary keeps primary bit 1 when other secondary bits remain",
			field: 70,
			initBitmap: func() *Bitmap {
				return &Bitmap{
					primary:   uint64(1) << 63,
					secondary: (uint64(1) << 58) | (uint64(1) << 50),
				}
			},
			wantPrimary:   uint64(1) << 63,
			wantSecondary: uint64(1) << 50,
		},
		{
			name:  "clear last secondary resets primary bit 1",
			field: 70,
			initBitmap: func() *Bitmap {
				return &Bitmap{
					primary:   (uint64(1) << 63) | (uint64(1) << 59),
					secondary: uint64(1) << 58,
				}
			},
			wantPrimary:   uint64(1) << 59,
			wantSecondary: 0,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			bm := tc.initBitmap()
			err := bm.Clear(tc.field)

			if tc.wantError {
				if err == nil {
					t.Fatalf("Clear() error = nil, want error containing %q", tc.errContains)
				}
				if tc.errContains != "" && !strings.Contains(err.Error(), tc.errContains) {
					t.Fatalf("Clear() error = %q, want substring %q", err.Error(), tc.errContains)
				}
				return
			}

			if err != nil {
				t.Fatalf("Clear() unexpected error: %v", err)
			}
			if bm.primary != tc.wantPrimary {
				t.Fatalf("primary = %064b, want %064b", bm.primary, tc.wantPrimary)
			}
			if bm.secondary != tc.wantSecondary {
				t.Fatalf("secondary = %064b, want %064b", bm.secondary, tc.wantSecondary)
			}
		})
	}
}

func TestBitwise_Has(t *testing.T) {
	tests := []struct {
		name          string
		field         Field
		initBitmap    func() *Bitmap
		want          bool
		wantPrimary   uint64
		wantSecondary uint64
		wantError     bool
		errContains   string
	}{
		{
			name:        "nil bitmap",
			field:       3,
			initBitmap:  func() *Bitmap { return nil },
			wantError:   true,
			errContains: "empty bitmap",
		},
		{
			name:  "invalid field zero",
			field: 0,
			initBitmap: func() *Bitmap {
				return &Bitmap{primary: uint64(1) << 59}
			},
			wantPrimary: uint64(1) << 59,
			wantError:   true,
			errContains: "invalid field entered",
		},
		{
			name:  "invalid secondary field",
			field: 150,
			initBitmap: func() *Bitmap {
				return &Bitmap{
					primary:   uint64(1) << 63,
					secondary: uint64(1) << 58,
				}
			},
			wantPrimary:   uint64(1) << 63,
			wantSecondary: uint64(1) << 58,
			wantError:     true,
			errContains:   "invalid field entered",
		},
		{
			name:  "primary field set among others",
			field: 5,
			initBitmap: func() *Bitmap {
				return &Bitmap{
					primary:   (uint64(1) << 59) | (uint64(1) << 61),
					secondary: uint64(1) << 58,
				}
			},
			want:          true,
			wantPrimary:   (uint64(1) << 59) | (uint64(1) << 61),
			wantSecondary: uint64(1) << 58,
		},
		{
			name:  "primary field not set",
			field: 2,
			initBitmap: func() *Bitmap {
				return &Bitmap{primary: uint64(1) << 59}
			},
			want:        false,
			wantPrimary: uint64(1) << 59,
		},
		{
			name:  "secondary field set",
			field: 70,
			initBitmap: func() *Bitmap {
				return &Bitmap{
					primary:   uint64(1) << 63,
					secondary: uint64(1) << 58,
				}
			},
			want:          true,
			wantPrimary:   uint64(1) << 63,
			wantSecondary: uint64(1) << 58,
		},
		{
			name:  "secondary field not set",
			field: 128,
			initBitmap: func() *Bitmap {
				return &Bitmap{
					primary:   uint64(1) << 63,
					secondary: uint64(1) << 58,
				}
			},
			want:          false,
			wantPrimary:   uint64(1) << 63,
			wantSecondary: uint64(1) << 58,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			bm := tc.initBitmap()
			got, err := bm.Has(tc.field)

			if tc.wantError {
				if err == nil {
					t.Fatalf("Has() error = nil, want error containing %q", tc.errContains)
				}
				if tc.errContains != "" && !strings.Contains(err.Error(), tc.errContains) {
					t.Fatalf("Has() error = %q, want substring %q", err.Error(), tc.errContains)
				}
				return
			}

			if err != nil {
				t.Fatalf("Has() unexpected error: %v", err)
			}
			if got != tc.want {
				t.Fatalf("Has() = %v, want %v", got, tc.want)
			}
			if bm.primary != tc.wantPrimary {
				t.Fatalf("primary = %064b, want %064b", bm.primary, tc.wantPrimary)
			}
			if bm.secondary != tc.wantSecondary {
				t.Fatalf("secondary = %064b, want %064b", bm.secondary, tc.wantSecondary)
			}
		})
	}
}

func TestBitwise_Fields(t *testing.T) {
	tests := []struct {
		name        string
		initBitmap  func() *Bitmap
		want        []Field
		wantError   bool
		errContains string
	}{
		{
			name:        "nil bitmap",
			initBitmap:  func() *Bitmap { return nil },
			wantError:   true,
			errContains: "empty bitmap",
		},
		{
			name:       "empty bitmap returns no fields",
			initBitmap: func() *Bitmap { return &Bitmap{} },
			want:       nil,
		},
		{
			name: "ignores secondary indicator bit 1 in primary",
			initBitmap: func() *Bitmap {
				return &Bitmap{primary: uint64(1) << 63}
			},
			want: nil,
		},
		{
			name: "primary fields sorted ascending",
			initBitmap: func() *Bitmap {
				return &Bitmap{
					primary: (uint64(1) << 62) | (uint64(1) << 59) | (uint64(1) << 0),
				}
			},
			want: []Field{2, 5, 64},
		},
		{
			name: "primary and secondary fields combined",
			initBitmap: func() *Bitmap {
				return &Bitmap{
					primary:   (uint64(1) << 63) | (uint64(1) << 59),
					secondary: (uint64(1) << 63) | (uint64(1) << 58) | (uint64(1) << 0),
				}
			},
			want: []Field{5, 65, 70, 128},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			bm := tc.initBitmap()
			got, err := bm.Fields()

			if tc.wantError {
				if err == nil {
					t.Fatalf("Fields() error = nil, want error containing %q", tc.errContains)
				}
				if tc.errContains != "" && !strings.Contains(err.Error(), tc.errContains) {
					t.Fatalf("Fields() error = %q, want substring %q", err.Error(), tc.errContains)
				}
				return
			}

			if err != nil {
				t.Fatalf("Fields() unexpected error: %v", err)
			}
			if !reflect.DeepEqual(got, tc.want) {
				t.Fatalf("Fields() = %v, want %v", got, tc.want)
			}
		})
	}
}

func TestByteToBitmap(t *testing.T) {
	makeFrame := func(mti [2]byte, primary uint64, secondary *uint64) []byte {
		size := 2 + 8
		if secondary != nil {
			size += 8
		}
		buf := make([]byte, size)
		copy(buf[0:2], mti[:])
		binary.BigEndian.PutUint64(buf[2:10], primary)
		if secondary != nil {
			binary.BigEndian.PutUint64(buf[10:18], *secondary)
		}
		return buf
	}

	secVal := uint64(0x0000000000000050)

	tests := []struct {
		name      string
		inbound   []byte
		wantPrim  uint64
		wantSec   uint64
		wantError bool
	}{
		{
			name:      "too short for primary bitmap",
			inbound:   []byte{0x04, 0x01, 0xF2, 0x3C, 0x00, 0x00, 0x08, 0xC0, 0x80},
			wantError: true,
		},
		{
			name:      "primary only exact boundary",
			inbound:   makeFrame([2]byte{0x04, 0x01}, 0x723C000008C08000, nil),
			wantPrim:  0x723C000008C08000,
			wantSec:   0,
			wantError: false,
		},
		{
			name:      "secondary flag set but truncated",
			inbound:   makeFrame([2]byte{0x04, 0x01}, 0xF23C000008C08000, nil),
			wantError: true,
		},
		{
			name:      "primary and secondary exact boundary",
			inbound:   makeFrame([2]byte{0x04, 0x01}, 0xF23C000008C08000, &secVal),
			wantPrim:  0xF23C000008C08000,
			wantSec:   secVal,
			wantError: false,
		},
		{
			name: "trailing field bytes do not break bitmap decode",
			inbound: append(
				makeFrame([2]byte{0x04, 0x01}, 0xF23C000008C08000, &secVal),
				0x16, 0x41, 0x11, 0x11,
			),
			wantPrim:  0xF23C000008C08000,
			wantSec:   secVal,
			wantError: false,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := ByteToBitmap(tc.inbound)
			if tc.wantError {
				if err == nil {
					t.Fatalf("expected error, got bitmap %+v", got)
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if got.primary != tc.wantPrim {
				t.Fatalf("primary = 0x%016x, want 0x%016x", got.primary, tc.wantPrim)
			}
			if got.secondary != tc.wantSec {
				t.Fatalf("secondary = 0x%016x, want 0x%016x", got.secondary, tc.wantSec)
			}
		})
	}
}
