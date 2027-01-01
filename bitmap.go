package iso8583

import (
	"encoding/binary"
	"fmt"
)

type Bitmap struct {
	primary   uint64
	secondary uint64
}

type Field int16

type PartReturn struct {
	part *uint64
	mask uint64
}

func (b *Bitmap) Part(field Field) (*PartReturn, error) {
	if b == nil {
		return nil, fmt.Errorf("empty bitmap")
	}

	var part *uint64
	var mask uint64

	switch {
	case field >= 2 && field <= 64:
		part = &b.primary
		mask = 1 << (64 - field)
	case field >= 65 && field <= 128:
		part = &b.secondary
		mask = 1 << (128 - field)
	default:
		return nil, fmt.Errorf("invalid field entered %d", field)
	}

	return &PartReturn{part, mask}, nil
}

func (b *Bitmap) Set(field Field) error {
	if b == nil {
		return fmt.Errorf("empty bitmap")
	}

	partReturn, partErr := b.Part(field)
	if partErr != nil {
		return partErr
	}

	if field >= 65 && field <= 128 {
		bitOneMask := uint64(1 << (64 - 1))
		op := b.primary | bitOneMask
		b.primary = op
	}

	op := *partReturn.part | partReturn.mask
	*partReturn.part = op

	return nil
}

func (b *Bitmap) Clear(field Field) error {
	if b == nil {
		return fmt.Errorf("empty bitmap")
	}

	partReturn, partErr := b.Part(field)
	if partErr != nil {
		return partErr
	}

	op := *partReturn.part &^ partReturn.mask
	*partReturn.part = op

	if field >= 65 && field <= 128 && b.secondary == 0 {
		bitOneMask := uint64(1 << (64 - 1))
		op := b.primary &^ bitOneMask
		b.primary = op
	}

	return nil
}

func (b *Bitmap) Has(field Field) (bool, error) {
	if b == nil {
		return false, fmt.Errorf("empty bitmap")
	}

	partReturn, partErr := b.Part(field)
	if partErr != nil {
		return false, partErr
	}

	op := *partReturn.part & partReturn.mask

	return op == partReturn.mask, nil
}

func (b *Bitmap) Fields() ([]Field, error) {
	if b == nil {
		return nil, fmt.Errorf("empty bitmap")
	}

	var validFields []Field

	for i := 2; i <= 128; i++ {
		has, hasErr := b.Has(Field(i))

		if hasErr != nil {
			return nil, hasErr
		}

		if has {
			validFields = append(validFields, Field(i))
		}
	}

	return validFields, nil
}

func NewBitmap() *Bitmap {
	return &Bitmap{
		primary:   0,
		secondary: 0,
	}
}

func (b *Bitmap) HasBitmaps() (bool, bool) {
	if b == nil || b.primary == 0 {
		return false, false
	}
	const secondaryIndicator = uint64(1) << 63
	hasSecondary := b.secondary != 0 || (b.primary&secondaryIndicator) != 0
	return true, hasSecondary
}

func ByteToBitmap(inbound []byte) (*Bitmap, error) {
	const mtiLen = 2
	if len(inbound) < mtiLen+8 {
		return nil, fmt.Errorf("inbound too short for bitmap: got %d bytes", len(inbound))
	}

	primary := binary.BigEndian.Uint64(inbound[mtiLen : mtiLen+8])

	var secondary uint64
	hasSecondary := (primary & (uint64(1) << 63)) != 0
	if hasSecondary {
		if len(inbound) < mtiLen+16 {
			return nil, fmt.Errorf("inbound too short for secondary bitmap: got %d bytes", len(inbound))
		}
		secondary = binary.BigEndian.Uint64(inbound[mtiLen+8 : mtiLen+16])
	}

	bitmap := Bitmap{
		primary:   primary,
		secondary: secondary,
	}

	return &bitmap, nil
}

func BitmapToByte(b *Bitmap) ([]byte, error) {
	var bitmapByte []byte
	if b == nil {
		return nil, fmt.Errorf("empty bitmap")
	}

	primary := b.primary
	secondary := b.secondary

	if (primary&(uint64(1)<<63)) != 0 && secondary == 0 {
		return nil, fmt.Errorf("secondary bitmap required when primary bit 1 is set")
	}

	var primBuf [8]byte
	binary.BigEndian.PutUint64(primBuf[:], primary)
	bitmapByte = append(bitmapByte, primBuf[:]...)

	if (primary & (uint64(1) << 63)) != 0 {
		var secBuf [8]byte
		binary.BigEndian.PutUint64(secBuf[:], secondary)
		bitmapByte = append(bitmapByte, secBuf[:]...)
	}

	return bitmapByte, nil
}
