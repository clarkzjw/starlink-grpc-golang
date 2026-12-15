package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	_ "github.com/clarkzjw/starlink-grpc-golang/pkg/spacex.com/api/device"
	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/reflect/protodesc"
	"google.golang.org/protobuf/reflect/protoregistry"
)

// Loading the device package also exercises descriptor initialization.
func TestGeneratedDescriptors(t *testing.T) {
	version, err := os.ReadFile("../../VERSION")
	if err != nil {
		t.Fatal(err)
	}
	targets, err := readSet(filepath.Join("../../protoset", strings.TrimSpace(string(version)), "dish.protoset"))
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range targets {
		got, err := protoregistry.GlobalFiles.FindFileByPath(want.GetName())
		if err != nil {
			t.Errorf("%s: %v", want.GetName(), err)
			continue
		}
		if !proto.Equal(protodesc.ToFileDescriptorProto(got), want) {
			t.Errorf("generated descriptor differs from archive: %s", want.GetName())
		}
	}
}
