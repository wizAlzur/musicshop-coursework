// Generates genuine protobuf/gRPC Go code with the official Go plugins.
// protocompile supplies the parser, so installing a system protoc is optional.
package main

import (
	"bytes"
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"github.com/bufbuild/protocompile"
	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/reflect/protodesc"
	"google.golang.org/protobuf/types/pluginpb"
)

func main() {
	if err := generate(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
func generate() error {
	names := []string{"identity/v1/identity.proto", "catalog/v1/catalog.proto", "ordering/v1/ordering.proto", "payment/v1/payment.proto"}
	compiler := protocompile.Compiler{Resolver: &protocompile.SourceResolver{ImportPaths: []string{"proto"}}}
	files, err := compiler.Compile(context.Background(), names...)
	if err != nil {
		return err
	}
	req := &pluginpb.CodeGeneratorRequest{FileToGenerate: names, Parameter: proto.String("module=musicshop")}
	for _, f := range files {
		req.ProtoFile = append(req.ProtoFile, protodesc.ToFileDescriptorProto(f))
	}
	data, err := proto.Marshal(req)
	if err != nil {
		return err
	}
	for _, plugin := range []string{"protoc-gen-go", "protoc-gen-go-grpc"} {
		cmd := exec.Command("go", "tool", plugin)
		cmd.Stdin = bytes.NewReader(data)
		cmd.Stderr = os.Stderr
		out, err := cmd.Output()
		if err != nil {
			return fmt.Errorf("%s: %w", plugin, err)
		}
		var response pluginpb.CodeGeneratorResponse
		if err := proto.Unmarshal(out, &response); err != nil {
			return err
		}
		if response.GetError() != "" {
			return fmt.Errorf("%s", response.GetError())
		}
		for _, file := range response.File {
			name := filepath.Clean(file.GetName())
			if filepath.IsAbs(name) || name == ".." || strings.HasPrefix(name, ".."+string(filepath.Separator)) {
				return fmt.Errorf("unsafe generated path")
			}
			if err := os.MkdirAll(filepath.Dir(name), 0755); err != nil {
				return err
			}
			if err := os.WriteFile(name, []byte(file.GetContent()), 0644); err != nil {
				return err
			}
			fmt.Println(name)
		}
	}
	return nil
}
