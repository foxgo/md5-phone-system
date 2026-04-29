package model

import "testing"

func TestRecordBinarySize(t *testing.T) {
	var r Record
	if got := r.Size(); got != EncodedRecordSize {
		t.Fatalf("expected %d bytes, got %d", EncodedRecordSize, got)
	}
}

func TestRecordMarshalUnmarshal(t *testing.T) {
	want := Record{Phone: 13800000000}
	copy(want.MD5[:], []byte{1, 2, 3, 4})

	buf := make([]byte, EncodedRecordSize)
	if err := want.MarshalTo(buf); err != nil {
		t.Fatal(err)
	}

	var got Record
	if err := got.Unmarshal(buf); err != nil {
		t.Fatal(err)
	}
	if got != want {
		t.Fatalf("got %+v want %+v", got, want)
	}
}