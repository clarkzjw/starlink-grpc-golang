// Command protoset inspects archived dish descriptors and generates Go bindings.
package main

import (
	"fmt"
	"log"
	"os"
	"os/exec"
	"path"
	"slices"
	"strings"

	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/reflect/protodesc"
	"google.golang.org/protobuf/types/descriptorpb"
)

type files []*descriptorpb.FileDescriptorProto

func readSet(filename string) (files, error) {
	data, err := os.ReadFile(filename)
	if err != nil {
		return nil, err
	}
	var set descriptorpb.FileDescriptorSet
	if err := proto.Unmarshal(data, &set); err != nil {
		return nil, fmt.Errorf("%s: %w", filename, err)
	}
	if _, err := protodesc.NewFiles(&set); err != nil {
		return nil, fmt.Errorf("%s: %w", filename, err)
	}

	var targets files
	for _, f := range set.File {
		if strings.HasPrefix(f.GetName(), "spacex_api/") || strings.HasPrefix(f.GetName(), "spacex/api/") {
			targets = append(targets, f)
		}
	}
	if len(targets) == 0 {
		return nil, fmt.Errorf("%s: no SpaceX descriptors", filename)
	}
	slices.SortFunc(targets, func(a, b *descriptorpb.FileDescriptorProto) int {
		return strings.Compare(a.GetName(), b.GetName())
	})
	return targets, nil
}

func goPackage(f *descriptorpb.FileDescriptorProto) string {
	if pkg := f.GetOptions().GetGoPackage(); pkg != "" {
		return pkg
	}
	// Files without go_package have historically had their own Go subpackage.
	name := strings.TrimPrefix(strings.TrimPrefix(f.GetName(), "spacex_api/"), "spacex/api/")
	return "spacex.com/api/" + strings.TrimSuffix(name, ".proto")
}

func protocArgs(targets files, input, out, module string) []string {
	args := []string{"--descriptor_set_in=" + input, "--go_out=" + out, "--go-grpc_out=" + out}
	options := []string{"module=" + module}
	for _, f := range targets {
		options = append(options, "M"+f.GetName()+"="+module+"/"+goPackage(f))
	}
	for _, opt := range options {
		args = append(args, "--go_opt="+opt, "--go-grpc_opt="+opt)
	}
	for _, f := range targets {
		args = append(args, f.GetName())
	}
	return args
}

func main() {
	log.SetFlags(0)
	args := os.Args[1:]
	switch {
	case len(args) == 2 && args[0] == "manifest":
		for _, f := range mustRead(args[1]) {
			fmt.Println(f.GetName())
		}
	case len(args) == 4 && args[0] == "generate":
		targets := mustRead(args[1])
		cmd := exec.Command("protoc", protocArgs(targets, args[1], args[2], args[3])...)
		cmd.Stdout, cmd.Stderr = os.Stdout, os.Stderr
		if err := cmd.Run(); err != nil {
			log.Fatal(err)
		}
	case len(args) == 3 && args[0] == "diff":
		old := mustRead(path.Join("protoset", args[1], "dish.protoset"))
		next := mustRead(path.Join("protoset", args[2], "dish.protoset"))
		fmt.Printf("# Firmware schema changes\n\n`%s` → `%s`\n\n", args[1], args[2])
		fmt.Print(diff(old, next))
	default:
		log.Fatal("usage: protoset manifest FILE | generate FILE OUT MODULE | diff OLD_VERSION NEW_VERSION")
	}
}

func mustRead(filename string) files {
	targets, err := readSet(filename)
	if err != nil {
		log.Fatal(err)
	}
	return targets
}
