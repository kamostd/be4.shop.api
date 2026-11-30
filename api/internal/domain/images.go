package domain

import (
	"fmt"

	"github.com/google/uuid"

	"shop_api/internal/core/apperrors"
)

const MaxImageSize = 5 << 20

type Image struct {
	id   uuid.UUID
	data []byte
}

func NewImage(data []byte) (Image, error) {
	id, err := uuid.NewV7()
	if err != nil {
		return Image{}, fmt.Errorf("image: id: %w", err)
	}

	i := Image{
		id:   id,
		data: cloneBytes(data),
	}
	if err := i.validate(); err != nil {
		return Image{}, err
	}
	return i, nil
}

func NewImageWithId(id uuid.UUID, data []byte) (Image, error) {
	if id == uuid.Nil {
		return Image{}, fmt.Errorf("image: id: %w", apperrors.ErrInvalid)
	}

	i := Image{
		id:   id,
		data: cloneBytes(data),
	}
	if err := i.validate(); err != nil {
		return Image{}, err
	}
	return i, nil
}

func RestoreImage(id uuid.UUID, data []byte) Image {
	return Image{
		id:   id,
		data: data,
	}
}

func (i *Image) validate() error {
	switch {
	case i.id == uuid.Nil:
		return fmt.Errorf("id: %w", apperrors.ErrEmpty)
	case len(i.data) == 0:
		return fmt.Errorf("image: %w", apperrors.ErrEmpty)
	case len(i.data) > MaxImageSize:
		return fmt.Errorf("image: size exceeds %d bytes: %w", MaxImageSize, apperrors.ErrInvalid)
	}
	return nil
}

func (i *Image) ID() uuid.UUID { return i.id }

func (i *Image) Data() []byte { return cloneBytes(i.data) }

func (i *Image) Size() int { return len(i.data) }

func (i *Image) Replace(data []byte) error {
	if len(data) == 0 {
		return fmt.Errorf("image: %w", apperrors.ErrEmpty)
	}
	if len(data) > MaxImageSize {
		return fmt.Errorf("image: size exceeds %d bytes: %w", MaxImageSize, apperrors.ErrInvalid)
	}

	i.data = cloneBytes(data)
	return nil
}

func cloneBytes(b []byte) []byte {
	if b == nil {
		return nil
	}

	c := make([]byte, len(b))
	copy(c, b)

	return c
}
