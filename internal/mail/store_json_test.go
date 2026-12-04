package mail

import "testing"

func TestEncodeJSONReturnsError(t *testing.T) {
	if _, err := encodeJSON(make(chan int)); err == nil {
		t.Fatal("unmarshalable value fell back instead of returning an error")
	}
}
