package main

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"google.golang.org/protobuf/encoding/prototext"
	"google.golang.org/protobuf/proto"
	pb "google.golang.org/protobuf/types/descriptorpb"
)

func TestGenerationPlan(t *testing.T) {
	set := &pb.FileDescriptorSet{File: []*pb.FileDescriptorProto{
		{Name: proto.String("spacex_api/new/feature.proto")},
		{Name: proto.String("google/protobuf/external.proto")},
		{Name: proto.String("spacex_api/device/a.proto"), Options: &pb.FileOptions{GoPackage: proto.String("spacex.com/api/device")}},
		{Name: proto.String("spacex/api/old.proto")},
	}}
	data, err := proto.Marshal(set)
	if err != nil {
		t.Fatal(err)
	}
	file := filepath.Join(t.TempDir(), "dish.protoset")
	if err := os.WriteFile(file, data, 0600); err != nil {
		t.Fatal(err)
	}
	targets, err := readSet(file)
	if err != nil {
		t.Fatal(err)
	}
	got := protocArgs(targets, file, "out", "example.com/pkg")
	want := []string{"--descriptor_set_in=" + file, "--go_out=out", "--go-grpc_out=out"}
	for _, opt := range []string{
		"module=example.com/pkg",
		"Mspacex/api/old.proto=example.com/pkg/spacex.com/api/old",
		"Mspacex_api/device/a.proto=example.com/pkg/spacex.com/api/device",
		"Mspacex_api/new/feature.proto=example.com/pkg/spacex.com/api/new/feature",
	} {
		want = append(want, "--go_opt="+opt, "--go-grpc_opt="+opt)
	}
	want = append(want, "spacex/api/old.proto", "spacex_api/device/a.proto", "spacex_api/new/feature.proto")
	if !slices.Equal(got, want) {
		t.Fatalf("unexpected protoc arguments: %q", got)
	}
}

func TestFirmwareTransition(t *testing.T) {
	archived := func(version string) files {
		t.Helper()
		fs, err := readSet(filepath.Join("../../protoset", version, "dish.protoset"))
		if err != nil {
			t.Fatal(err)
		}
		return fs
	}
	old, next := archived("2026.11.18.mr91617.1"), archived("2026.11.23.mr91993")
	forward := diff(old, next)
	for _, line := range []string{
		"## Added",
		"message SpaceX.API.Device.DishBatteryResponse",
		"field SpaceX.API.Device.WifiConfig.Network #1037 string hotspot20_domain",
		"file spacex_api/telemetron/public/integrations/enums/mini2_dish_led_state.proto",
	} {
		if !strings.Contains(forward, line) {
			t.Errorf("missing %q", line)
		}
	}
	if rollback := diff(next, old); rollback != strings.Replace(forward, "## Added", "## Removed", 1) {
		t.Error("rollback should reverse additions")
	}
	slices.Reverse(next)
	if diff(old, next) != forward {
		t.Error("file order changed report")
	}
	if diff(old, old) != "No API declaration changes detected.\n" {
		t.Error("identical inputs produced changes")
	}
}

func TestChangedDeclarations(t *testing.T) {
	f := &pb.FileDescriptorProto{}
	err := prototext.Unmarshal([]byte(`
        package: "test"
        message_type: {
            name: "Msg"
            field: { name: "state" number: 1 type: TYPE_BOOL }
        }
        enum_type: { name: "Kind" value: { name: "A" number: 1 } }
        service: {
            name: "API"
            method: { name: "Call" input_type: ".test.Msg" output_type: ".test.Msg" }
        }
    `), f)
	if err != nil {
		t.Fatal(err)
	}
	next := proto.CloneOf(f)
	field := next.MessageType[0].Field[0]
	field.Name = proto.String("label")
	field.Type = pb.FieldDescriptorProto_TYPE_STRING.Enum()
	field.Options = &pb.FieldOptions{Deprecated: proto.Bool(true)}
	next.Service[0].Method[0].ServerStreaming = proto.Bool(true)
	next.EnumType[0].Value[0].Number = proto.Int32(2)
	report := diff(files{f}, files{next})
	for _, want := range []string{
		"## Changed (3)",
		"field test.Msg #1: bool state → string label [deprecated]",
		"returns (stream .test.Msg)",
		"value test.Kind.A: = 1 → = 2",
	} {
		if !strings.Contains(report, want) {
			t.Errorf("missing %q in %s", want, report)
		}
	}
}
