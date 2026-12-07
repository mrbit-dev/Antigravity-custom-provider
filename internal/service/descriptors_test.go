package service

import (
	"strings"
	"testing"
)

func TestGenerateDescriptor(t *testing.T) {
	d, err := Generate(`/opt/arg-luna`)
	if err != nil {
		t.Fatal(err)
	}
	if d.Path == "" || !strings.Contains(d.Content, "arg-luna") || !strings.Contains(d.Content, "serve") {
		t.Fatalf("%#v", d)
	}
}
