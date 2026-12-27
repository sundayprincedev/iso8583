package iso8583

import (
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
