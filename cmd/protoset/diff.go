package main

import (
	"fmt"
	"slices"
	"strconv"
	"strings"

	pb "google.golang.org/protobuf/types/descriptorpb"
)

// Index declarations by identity so descriptor ordering never produces a diff.
// Field numbers identify wire slots, even when a field gets renamed or reused.
type schema map[string]string

func describe(targets files) schema {
	s := schema{}
	for _, f := range targets {
		pkg := f.GetPackage() + "."
		s["file "+f.GetName()] = fmt.Sprintf("%s package %s", f.GetSyntax(), f.GetPackage()) + deprecated(f.GetOptions().GetDeprecated())
		for _, msg := range f.MessageType {
			s.message(pkg, msg)
		}
		for _, enum := range f.EnumType {
			s.enum(pkg, enum)
		}
		for _, svc := range f.Service {
			name := pkg + svc.GetName()
			s["service "+name] = deprecated(svc.GetOptions().GetDeprecated())
			for _, rpc := range svc.Method {
				s["rpc "+name+"."+rpc.GetName()] = fmt.Sprintf("(%s) returns (%s)%s",
					rpcType(rpc.GetInputType(), rpc.GetClientStreaming()),
					rpcType(rpc.GetOutputType(), rpc.GetServerStreaming()),
					deprecated(rpc.GetOptions().GetDeprecated()))
			}
		}
	}
	return s
}

func rpcType(name string, stream bool) string {
	if stream {
		return "stream " + name
	}
	return name
}

func deprecated(value bool) string {
	if value {
		return " [deprecated]"
	}
	return ""
}

func (s schema) message(prefix string, msg *pb.DescriptorProto) {
	name := prefix + msg.GetName()
	s["message "+name] = deprecated(msg.GetOptions().GetDeprecated())
	for _, r := range msg.ReservedRange {
		// Message ranges use an exclusive end, unlike enum ranges.
		s.reserve(name, r.GetStart(), r.GetEnd()-1)
	}
	for _, n := range msg.ReservedName {
		s["reserved "+name+"."+n] = ""
	}
	for _, f := range msg.Field {
		typ := f.GetTypeName()
		if typ == "" {
			typ = strings.ToLower(strings.TrimPrefix(f.GetType().String(), "TYPE_"))
		}
		switch {
		case f.GetProto3Optional():
			typ = "optional " + typ
		case f.OneofIndex != nil:
			typ = "oneof " + msg.OneofDecl[f.GetOneofIndex()].GetName() + " " + typ
		case f.GetLabel() == pb.FieldDescriptorProto_LABEL_REPEATED:
			typ = "repeated " + typ
		case f.GetLabel() == pb.FieldDescriptorProto_LABEL_REQUIRED:
			typ = "required " + typ
		}
		key := fmt.Sprintf("field %s #%d", name, f.GetNumber())
		s[key] = typ + " " + f.GetName() + deprecated(f.GetOptions().GetDeprecated())
	}
	for _, child := range msg.NestedType {
		s.message(name+".", child)
	}
	for _, enum := range msg.EnumType {
		s.enum(name+".", enum)
	}
}

func (s schema) enum(prefix string, enum *pb.EnumDescriptorProto) {
	name := prefix + enum.GetName()
	s["enum "+name] = deprecated(enum.GetOptions().GetDeprecated())
	for _, r := range enum.ReservedRange {
		s.reserve(name, r.GetStart(), r.GetEnd())
	}
	for _, n := range enum.ReservedName {
		s["reserved "+name+"."+n] = ""
	}
	// Multiple enum names can share the same number.
	for _, v := range enum.Value {
		s["value "+name+"."+v.GetName()] = fmt.Sprintf("= %d%s", v.GetNumber(), deprecated(v.GetOptions().GetDeprecated()))
	}
}

func (s schema) reserve(name string, start, end int32) {
	key := fmt.Sprintf("reserved %s #%d", name, start)
	s[key] = ""
	if start != end {
		s[key] = fmt.Sprintf("through #%d", end)
	}
}

// Keep field numbers in numeric order within a message.
func compareLines(a, b string) int {
	left, x, numbered := strings.Cut(a, " #")
	right, y, _ := strings.Cut(b, " #")
	if numbered && left == right {
		x, _, _ = strings.Cut(x, " ")
		y, _, _ = strings.Cut(y, " ")
		i, _ := strconv.Atoi(strings.TrimSuffix(x, ":"))
		j, _ := strconv.Atoi(strings.TrimSuffix(y, ":"))
		return i - j
	}
	return strings.Compare(a, b)
}

func diff(old, next files) string {
	a, b := describe(old), describe(next)
	var added, removed, changed []string
	for key, before := range a {
		after, ok := b[key]
		switch {
		case !ok:
			removed = append(removed, strings.TrimSpace(key+" "+before))
		case before != after:
			changed = append(changed, fmt.Sprintf("%s: %s → %s", key, signature(before), signature(after)))
		}
	}
	for key, after := range b {
		if _, ok := a[key]; !ok {
			added = append(added, strings.TrimSpace(key+" "+after))
		}
	}
	var report strings.Builder
	section := func(title string, lines []string) {
		if len(lines) == 0 {
			return
		}
		slices.SortFunc(lines, compareLines)
		fmt.Fprintf(&report, "## %s (%d)\n\n```text\n%s\n```\n\n", title, len(lines), strings.Join(lines, "\n"))
	}
	section("Removed", removed)
	section("Changed", changed)
	section("Added", added)
	if report.Len() == 0 {
		return "No API declaration changes detected.\n"
	}
	return strings.TrimSpace(report.String()) + "\n"
}

func signature(value string) string {
	if value == "" {
		return "[active]"
	}
	return strings.TrimSpace(value)
}
