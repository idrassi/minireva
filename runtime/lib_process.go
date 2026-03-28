/*
minireva
Copyright (c) 2026 Mounir IDRASSI
Licensed under the MIT License. See LICENSE file in the project root for full license information.
*/

package runtime

import (
	"bytes"
	"fmt"
	"os/exec"
	"sort"
	"strings"

	gos "os"
)

type processSpec struct {
	Command    string
	Args       []string
	Stdin      string
	Cwd        string
	Env        map[string]*string
	InheritEnv bool
}

func processField(tbl *TableVal, name string) Value {
	return RawGet(tbl, String(name))
}

func processStringArray(v Value) ([]string, error) {
	if v == nil || v == Nil {
		return nil, nil
	}
	tbl, ok := v.(*TableVal)
	if !ok {
		return nil, fmt.Errorf("process.run: expected table of strings")
	}
	values := make([]string, 0, len(tbl.Arr))
	for _, item := range tbl.Arr {
		values = append(values, strVal(item))
	}
	return values, nil
}

func processEnvOverrides(v Value) (map[string]*string, error) {
	if v == nil || v == Nil {
		return nil, nil
	}
	tbl, ok := v.(*TableVal)
	if !ok {
		return nil, fmt.Errorf("process.run: env must be a table")
	}
	result := make(map[string]*string, len(tbl.Map)+len(tbl.HashKeys))
	for key, item := range tbl.Map {
		if item == Nil {
			result[key] = nil
			continue
		}
		value := strVal(item)
		result[key] = &value
	}
	for _, entry := range tbl.HashKeys {
		key, ok := entry.Key.(*StringVal)
		if !ok {
			return nil, fmt.Errorf("process.run: env keys must be strings")
		}
		if entry.Value == Nil {
			result[key.V] = nil
			continue
		}
		value := strVal(entry.Value)
		result[key.V] = &value
	}
	return result, nil
}

func mergeProcessEnv(inherit bool, overrides map[string]*string) []string {
	base := make(map[string]string)
	if inherit {
		for _, entry := range gos.Environ() {
			name, value, found := strings.Cut(entry, "=")
			if !found {
				continue
			}
			base[name] = value
		}
	}
	for key, value := range overrides {
		if value == nil {
			delete(base, key)
			continue
		}
		base[key] = *value
	}
	keys := make([]string, 0, len(base))
	for key := range base {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	result := make([]string, 0, len(keys))
	for _, key := range keys {
		result = append(result, key+"="+base[key])
	}
	return result
}

func parseProcessSpec(args []Value) (processSpec, error) {
	spec := processSpec{InheritEnv: true}
	if len(args) < 1 {
		return spec, fmt.Errorf("process.run: missing command")
	}
	if tbl, ok := args[0].(*TableVal); ok {
		command := processField(tbl, "command")
		if command == Nil {
			command = processField(tbl, "cmd")
		}
		spec.Command = strVal(command)
		var err error
		spec.Args, err = processStringArray(processField(tbl, "args"))
		if err != nil {
			return spec, err
		}
		if stdin := processField(tbl, "stdin"); stdin != Nil {
			spec.Stdin = strVal(stdin)
		}
		if cwd := processField(tbl, "cwd"); cwd != Nil {
			spec.Cwd = strVal(cwd)
		}
		spec.Env, err = processEnvOverrides(processField(tbl, "env"))
		if err != nil {
			return spec, err
		}
		if inherit := processField(tbl, "inherit_env"); inherit != Nil {
			spec.InheritEnv = IsTruthy(inherit)
		}
	} else {
		spec.Command = strVal(args[0])
		if len(args) >= 2 {
			if tbl, ok := args[1].(*TableVal); ok {
				var err error
				spec.Args, err = processStringArray(tbl)
				if err != nil {
					return spec, err
				}
				if len(args) >= 3 {
					options, ok := args[2].(*TableVal)
					if !ok {
						return spec, fmt.Errorf("process.run: options must be a table")
					}
					if stdin := processField(options, "stdin"); stdin != Nil {
						spec.Stdin = strVal(stdin)
					}
					if cwd := processField(options, "cwd"); cwd != Nil {
						spec.Cwd = strVal(cwd)
					}
					spec.Env, err = processEnvOverrides(processField(options, "env"))
					if err != nil {
						return spec, err
					}
					if inherit := processField(options, "inherit_env"); inherit != Nil {
						spec.InheritEnv = IsTruthy(inherit)
					}
				}
			} else {
				spec.Args = make([]string, 0, len(args)-1)
				for _, arg := range args[1:] {
					spec.Args = append(spec.Args, strVal(arg))
				}
			}
		}
	}
	if spec.Command == "" {
		return spec, fmt.Errorf("process.run: missing command")
	}
	return spec, nil
}

// process.run(spec) -> result, err
func LibProcessRun(args []Value) Value {
	spec, err := parseProcessSpec(args)
	if err != nil {
		return Pack(Nil, String(err.Error()))
	}

	cmd := exec.Command(spec.Command, spec.Args...)
	if spec.Cwd != "" {
		cmd.Dir = spec.Cwd
	}
	if spec.InheritEnv || len(spec.Env) > 0 {
		cmd.Env = mergeProcessEnv(spec.InheritEnv, spec.Env)
	}
	cmd.Stdin = strings.NewReader(spec.Stdin)

	var stdoutBuf bytes.Buffer
	var stderrBuf bytes.Buffer
	cmd.Stdout = &stdoutBuf
	cmd.Stderr = &stderrBuf

	runErr := cmd.Run()
	exitCode := 0
	success := true
	if runErr != nil {
		if exitErr, ok := runErr.(*exec.ExitError); ok {
			exitCode = exitErr.ExitCode()
			success = false
		} else {
			return Pack(Nil, String(runErr.Error()))
		}
	}

	result := Table()
	TableSet(result, String("stdout"), String(stdoutBuf.String()))
	TableSet(result, String("stderr"), String(stderrBuf.String()))
	TableSet(result, String("code"), Integer(int64(exitCode)))
	TableSet(result, String("success"), Bool(success))
	if cmd.Process != nil {
		TableSet(result, String("pid"), Integer(int64(cmd.Process.Pid)))
	}
	return Pack(result, Nil)
}

func registerProcessLib() {
	lib := Table()
	TableSet(lib, String("run"), &FuncVal{Fn: LibProcessRun})
	setGlobalDirect("process", lib)
}
