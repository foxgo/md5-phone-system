package model

import (
	"encoding/binary"
	"errors"
)

const EncodedRecordSize = 24

type Record struct {
	MD5   [16]byte
	Phone uint64
}

func (Record) Size() int {
	return EncodedRecordSize
}

func (r Record) MarshalTo(dst []byte) error {
	if len(dst) != EncodedRecordSize {
		return errors.New("invalid record buffer size")
	}
	copy(dst[:16], r.MD5[:])
	binary.BigEndian.PutUint64(dst[16:], r.Phone)
	return nil
}

func (r *Record) Unmarshal(src []byte) error {
	if len(src) != EncodedRecordSize {
		return errors.New("invalid record buffer size")
	}
	copy(r.MD5[:], src[:16])
	r.Phone = binary.BigEndian.Uint64(src[16:])
	return nil
}