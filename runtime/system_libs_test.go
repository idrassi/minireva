/*
minireva
Copyright (c) 2026 Mounir IDRASSI
Licensed under the MIT License. See LICENSE file in the project root for full license information.
*/

package runtime

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func pairValue(t *testing.T, v Value) Value {
	t.Helper()
	errVal := Unpack(v, 1)
	if errVal != Nil {
		t.Fatalf("expected success pair, got err=%s", ToString(errVal))
	}
	return Unpack(v, 0)
}

func stringArrayTable(values ...string) *TableVal {
	tbl := Table()
	for _, value := range values {
		tbl.Arr = append(tbl.Arr, String(value))
	}
	return tbl
}

func helperProcessSpec(mode string) *TableVal {
	self, err := os.Executable()
	if err != nil {
		panic(err)
	}
	spec := Table()
	TableSet(spec, String("command"), String(self))
	TableSet(spec, String("args"), stringArrayTable("-test.run=TestProcessHelper", "--", mode))
	env := Table()
	TableSet(env, String("GO_WANT_HELPER_PROCESS"), String("1"))
	TableSet(spec, String("env"), env)
	TableSet(spec, String("inherit_env"), Bool(true))
	return spec
}

func captureStderr(t *testing.T, fn func()) string {
	t.Helper()
	old := os.Stderr
	reader, writer, err := os.Pipe()
	if err != nil {
		t.Fatalf("pipe: %v", err)
	}
	os.Stderr = writer
	defer func() {
		os.Stderr = old
	}()
	fn()
	if err := writer.Close(); err != nil {
		t.Fatalf("close writer: %v", err)
	}
	data, err := io.ReadAll(reader)
	if err != nil {
		t.Fatalf("read stderr: %v", err)
	}
	return string(data)
}

func TestJSONEncodeDecode(t *testing.T) {
	ResetState()
	value := Table()
	TableSet(value, String("name"), String("minireva"))
	TableSet(value, String("enabled"), Bool(true))
	items := Table()
	items.Arr = append(items.Arr, Integer(1), Integer(2), Integer(3))
	TableSet(value, String("items"), items)

	encodedVal := pairValue(t, LibJSONEncode([]Value{value}))
	encoded, ok := encodedVal.(*StringVal)
	if !ok {
		t.Fatalf("expected encoded string, got %T", encodedVal)
	}
	if !strings.Contains(encoded.V, `"name":"minireva"`) {
		t.Fatalf("encoded JSON missing expected field: %s", encoded.V)
	}

	decodedVal := pairValue(t, LibJSONDecode([]Value{encoded}))
	decoded, ok := decodedVal.(*TableVal)
	if !ok {
		t.Fatalf("expected decoded table, got %T", decodedVal)
	}
	if got := ToString(TableGet(decoded, String("name"))); got != "minireva" {
		t.Fatalf("expected decoded name, got %q", got)
	}
	decodedItems, ok := TableGet(decoded, String("items")).(*TableVal)
	if !ok {
		t.Fatalf("expected decoded items array, got %T", TableGet(decoded, String("items")))
	}
	if got := ToString(RawGet(decodedItems, Integer(2))); got != "2" {
		t.Fatalf("expected decoded items[2] = 2, got %q", got)
	}
}

func TestProcessRunCapturesStreams(t *testing.T) {
	ResetState()
	spec := helperProcessSpec("echo")
	TableSet(spec, String("stdin"), String("payload"))

	resultVal := pairValue(t, LibProcessRun([]Value{spec}))
	result, ok := resultVal.(*TableVal)
	if !ok {
		t.Fatalf("expected result table, got %T", resultVal)
	}
	if got := ToString(TableGet(result, String("stdout"))); got != "out:payload" {
		t.Fatalf("expected stdout capture, got %q", got)
	}
	if got := ToString(TableGet(result, String("stderr"))); got != "err:payload" {
		t.Fatalf("expected stderr capture, got %q", got)
	}
	if success, ok := TableGet(result, String("success")).(*BoolVal); !ok || !success.V {
		t.Fatalf("expected success=true, got %v", TableGet(result, String("success")))
	}
}

func TestProcessRunCapturesExitCode(t *testing.T) {
	ResetState()
	spec := helperProcessSpec("fail")

	resultVal := pairValue(t, LibProcessRun([]Value{spec}))
	result, ok := resultVal.(*TableVal)
	if !ok {
		t.Fatalf("expected result table, got %T", resultVal)
	}
	if success, ok := TableGet(result, String("success")).(*BoolVal); !ok || success.V {
		t.Fatalf("expected success=false, got %v", TableGet(result, String("success")))
	}
	if code, ok := TableGet(result, String("code")).(*IntegerVal); !ok || code.V != 7 {
		t.Fatalf("expected exit code 7, got %v", TableGet(result, String("code")))
	}
	if got := ToString(TableGet(result, String("stderr"))); got != "boom" {
		t.Fatalf("expected stderr boom, got %q", got)
	}
}

func TestIoCloseDelegatesToHandle(t *testing.T) {
	ResetState()
	path := filepath.Join(t.TempDir(), "close.txt")

	handleVal := LibIoOpen([]Value{String(path), String("w")})
	handle, ok := handleVal.(*TableVal)
	if !ok {
		t.Fatalf("expected file handle, got %T", handleVal)
	}

	closed := LibIoClose([]Value{handle})
	if b, ok := closed.(*BoolVal); !ok || !b.V {
		t.Fatalf("expected io.close to succeed, got %v", closed)
	}

	writeFn, ok := TableGet(handle, String("write")).(*FuncVal)
	if !ok {
		t.Fatal("expected file handle write method")
	}
	if got := writeFn.Fn([]Value{handle, String("still open")}); got != Nil {
		t.Fatalf("expected writes on closed handle to fail, got %v", got)
	}

	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read closed file: %v", err)
	}
	if string(data) != "" {
		t.Fatalf("expected closed file to remain empty, got %q", string(data))
	}
}

func TestOsDateUsesProvidedTimeArgument(t *testing.T) {
	ResetState()
	ts := Integer(0)
	expected := timeFromValue(ts)

	formatted := LibOsDate([]Value{String("%Y-%m-%d"), ts})
	if got := ToString(formatted); got != expected.Format("2006-01-02") {
		t.Fatalf("expected formatted time %q, got %q", expected.Format("2006-01-02"), got)
	}

	tableVal := LibOsDate([]Value{String("*t"), ts})
	table, ok := tableVal.(*TableVal)
	if !ok {
		t.Fatalf("expected os.date('*t') table, got %T", tableVal)
	}
	if got := ToString(TableGet(table, String("year"))); got != fmt.Sprint(expected.Year()) {
		t.Fatalf("expected year %d, got %s", expected.Year(), got)
	}
}

func TestLogInfoWritesStructuredJSON(t *testing.T) {
	ResetState()
	pairValue(t, LibLogSetLevel([]Value{String("debug")}))
	fields := Table()
	TableSet(fields, String("module"), String("runtime"))
	TableSet(fields, String("count"), Integer(2))

	stderr := captureStderr(t, func() {
		pairValue(t, LibLogInfo([]Value{String("hello"), fields}))
	})
	line := strings.TrimSpace(stderr)
	if line == "" {
		t.Fatal("expected structured log output")
	}

	var record map[string]interface{}
	if err := json.Unmarshal([]byte(line), &record); err != nil {
		t.Fatalf("invalid log JSON: %v", err)
	}
	if got := fmt.Sprint(record["level"]); got != "info" {
		t.Fatalf("expected level info, got %q", got)
	}
	if got := fmt.Sprint(record["msg"]); got != "hello" {
		t.Fatalf("expected msg hello, got %q", got)
	}
	if got := fmt.Sprint(record["module"]); got != "runtime" {
		t.Fatalf("expected module runtime, got %q", got)
	}
}

func TestProcessHelper(t *testing.T) {
	if os.Getenv("GO_WANT_HELPER_PROCESS") != "1" {
		return
	}
	args := os.Args
	sep := -1
	for i, arg := range args {
		if arg == "--" {
			sep = i
			break
		}
	}
	if sep < 0 || sep+1 >= len(args) {
		fmt.Fprint(os.Stderr, "missing helper mode")
		os.Exit(2)
	}

	switch args[sep+1] {
	case "echo":
		data, _ := io.ReadAll(os.Stdin)
		fmt.Fprint(os.Stdout, "out:"+string(data))
		fmt.Fprint(os.Stderr, "err:"+string(data))
		os.Exit(0)
	case "fail":
		fmt.Fprint(os.Stderr, "boom")
		os.Exit(7)
	default:
		fmt.Fprint(os.Stderr, "unknown helper mode")
		os.Exit(2)
	}
}
