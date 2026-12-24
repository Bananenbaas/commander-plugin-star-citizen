package main

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

const (
	repoRoot = "../../.."
	types    = "sc/game/telemetry/v1/types.proto"
	api      = "sc/game/telemetry/v1/api.proto"
)

const typesText = `syntax = "proto3";

package sc.game.telemetry.v1;

// How the player moves
enum Locomotion {
    LOCOMOTION_UNSPECIFIED = 0;
    LOCOMOTION_ON_FOOT = 1;
    LOCOMOTION_SEATED = 2;
}

message ActorState {
    Locomotion locomotion = 1;
    string seat_name = 2;
}

message VehicleShields {
    float level = 1;
    repeated float faces = 2;
}
`

const apiText = `syntax = "proto3";

package sc.game.telemetry.v1;

import "sc/game/telemetry/v1/types.proto";

message StreamRequest {}

message StreamResponse {
    ActorState actor = 1;
    optional VehicleShields shields = 2;
}

service Telemetry {
    rpc Stream(StreamRequest) returns (stream StreamResponse) {}
}
`

const usedText = "ActorState.locomotion\nVehicleShields.level\n"

var program string

func TestMain(m *testing.M) {
	os.Exit(runWithProgram(m))
}

func runWithProgram(m *testing.M) int {
	folder, err := os.MkdirTemp("", "sdkwatch-")
	if err != nil {
		fmt.Println(err)
		return 1
	}
	defer os.RemoveAll(folder)
	program = filepath.Join(folder, "sdkwatch.exe")
	if output, err := exec.Command("go", "build", "-o", program, ".").CombinedOutput(); err != nil {
		fmt.Printf("%v\n%s", err, output)
		return 1
	}
	return m.Run()
}

type folders struct{ repo, sdk, used, summary string }

func newFolders(t *testing.T) folders {
	t.Helper()
	root := t.TempDir()
	f := folders{
		repo:    filepath.Join(root, "repo"),
		sdk:     filepath.Join(root, "sdk"),
		used:    filepath.Join(root, "used.txt"),
		summary: filepath.Join(root, "summary.txt"),
	}
	write(t, f.used, usedText)
	write(t, filepath.Join(f.repo, "proto", "README.md"), "Ours\n")
	write(t, filepath.Join(f.repo, "proto", "SDK_TAG"), "sc-1.0.0\n")
	for _, folder := range []string{filepath.Join(f.repo, "proto"), filepath.Join(f.sdk, sdkSchemas)} {
		write(t, filepath.Join(folder, types), typesText)
		write(t, filepath.Join(folder, api), apiText)
	}
	for _, folder := range []string{filepath.Join(f.repo, repoLicenses), f.sdk} {
		write(t, filepath.Join(folder, "LICENSE"), "The terms\n")
		write(t, filepath.Join(folder, "NOTICE"), "The notice\n")
	}
	write(t, filepath.Join(f.sdk, versionFile), "| Item | Value |\n|---|---|\n| Game version | Star Citizen Alpha 5.1.0 |\n")
	return f
}

func (f folders) schema(name string) string { return filepath.Join(f.sdk, sdkSchemas, name) }

func (f folders) edit(t *testing.T, name, old, new string) {
	t.Helper()
	text := read(t, f.schema(name))
	if !strings.Contains(text, old) {
		t.Fatalf("%s does not hold %q", name, old)
	}
	write(t, f.schema(name), strings.Replace(text, old, new, 1))
}

func (f folders) compare(t *testing.T, wantCode int) string {
	t.Helper()
	command := exec.Command(program, "-old", f.repo, "-new", f.sdk, "-used", f.used, "-out", f.summary)
	output, err := command.CombinedOutput()
	var failed *exec.ExitError
	if err != nil && !errors.As(err, &failed) {
		t.Fatal(err)
	}
	if code := command.ProcessState.ExitCode(); code != wantCode {
		t.Errorf("exit code %d, want %d\n%s", code, wantCode, output)
	}
	if wantCode == exitFailed {
		return string(output)
	}
	summary := read(t, f.summary)
	if !regexp.MustCompile(`^[A-Za-z0-9_./ ,:;()+!\n-]*$`).MatchString(summary) {
		t.Errorf("the summary holds other characters:\n%s", summary)
	}
	return summary
}

func write(t *testing.T, path, text string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(text), 0o644); err != nil {
		t.Fatal(err)
	}
}

func read(t *testing.T, path string) string {
	t.Helper()
	text, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return string(text)
}

func wantLines(t *testing.T, summary string, lines ...string) {
	t.Helper()
	for _, line := range lines {
		if !strings.Contains("\n"+summary, "\n"+line+"\n") {
			t.Errorf("no line %q in\n%s", line, summary)
		}
	}
}

func wantNoReason(t *testing.T, summary string) {
	t.Helper()
	if strings.Contains(summary, reasonPrefix) {
		t.Errorf("a person is called:\n%s", summary)
	}
}

func TestNoChange(t *testing.T) {
	summary := newFolders(t).compare(t, exitFine)
	if want := "Game version: Alpha 5.1.0\n\nNo changes in the telemetry schema.\n"; summary != want {
		t.Errorf("summary %q, want %q", summary, want)
	}
}

func TestAddedField(t *testing.T) {
	f := newFolders(t)
	f.edit(t, types, "repeated float faces = 2;", "repeated float faces = 2;\n    optional float shield_heat = 3;")
	summary := f.compare(t, exitFine)
	wantLines(t, summary,
		"+ VehicleShields.shield_heat (optional float, number 3)",
		"! sc/game/telemetry/v1/types.proto")
	wantNoReason(t, summary)
}

func TestAddedMessageEnumAndMethod(t *testing.T) {
	f := newFolders(t)
	f.edit(t, api, "message StreamRequest {}", `message StreamRequest {}
message Heat { map<string, Kind> kinds = 1; enum Kind { KIND_UNSPECIFIED = 0; } }`)
	f.edit(t, api, "service Telemetry {", "service Telemetry {\n    rpc Cool(Heat) returns (Heat) {}")
	wantLines(t, f.compare(t, exitFine),
		"+ message Heat",
		"+ Heat.kinds (map of string to Heat.Kind, number 1)",
		"+ enum Heat.Kind",
		"+ Heat.Kind.KIND_UNSPECIFIED (number 0)",
		"+ Telemetry.Cool (Heat to Heat)")
}

func TestRemovedEnumValue(t *testing.T) {
	f := newFolders(t)
	f.edit(t, types, "    LOCOMOTION_SEATED = 2;\n", "")
	summary := f.compare(t, exitFine)
	wantLines(t, summary, "- Locomotion.LOCOMOTION_SEATED (number 2)")
	wantNoReason(t, summary)
}

func TestUnusedFieldGone(t *testing.T) {
	f := newFolders(t)
	f.edit(t, types, "    string seat_name = 2;\n", "")
	summary := f.compare(t, exitFine)
	wantLines(t, summary, "- ActorState.seat_name (string, number 2)")
	wantNoReason(t, summary)
}

func TestUsedFieldGone(t *testing.T) {
	f := newFolders(t)
	f.edit(t, types, "    Locomotion locomotion = 1;\n", "")
	wantLines(t, f.compare(t, exitPerson),
		"Needs a look: a field the plugin uses is gone",
		"- ActorState.locomotion (Locomotion, number 1), used by the plugin")
}

func TestUsedFieldChanged(t *testing.T) {
	for change, want := range map[string]string{
		"double level = 1;":         "double, number 1",
		"float level = 7;":          "float, number 7",
		"repeated float level = 1;": "repeated float, number 1",
		"optional float level = 1;": "optional float, number 1",
	} {
		f := newFolders(t)
		f.edit(t, types, "float level = 1;", change)
		wantLines(t, f.compare(t, exitPerson),
			"Needs a look: a field the plugin uses changed",
			"! VehicleShields.level (float, number 1) is now ("+want+"), used by the plugin")
	}
}

func TestUsedFieldsComeFirst(t *testing.T) {
	f := newFolders(t)
	f.edit(t, types, "    string seat_name = 2;\n", "")
	f.edit(t, types, "    float level = 1;\n", "")
	summary := f.compare(t, exitPerson)
	if strings.Index(summary, "- VehicleShields.level") > strings.Index(summary, "- ActorState.seat_name") {
		t.Errorf("the used field comes later:\n%s", summary)
	}
}

func TestNewPackageVersion(t *testing.T) {
	f := newFolders(t)
	write(t, f.schema("sc/game/telemetry/v2/types.proto"), strings.ReplaceAll(typesText, "v1", "v2"))
	wantLines(t, f.compare(t, exitPerson),
		"Needs a look: a file was added",
		"+ sc/game/telemetry/v2/types.proto",
		"+ sc.game.telemetry.v2.VehicleShields.level (float, number 1)")
}

func TestFileRemoved(t *testing.T) {
	f := newFolders(t)
	if err := os.Remove(f.schema(api)); err != nil {
		t.Fatal(err)
	}
	wantLines(t, f.compare(t, exitPerson),
		"Needs a look: a file was removed",
		"- sc/game/telemetry/v1/api.proto",
		"- message StreamRequest")
}

func TestLicenseChanged(t *testing.T) {
	for _, name := range []string{"LICENSE", "NOTICE"} {
		f := newFolders(t)
		write(t, filepath.Join(f.sdk, name), "Other terms\n")
		wantLines(t, f.compare(t, exitPerson),
			"Needs a look: the license or the notice changed",
			"No changes in the telemetry schema.",
			"! "+name)

		if err := os.Remove(filepath.Join(f.sdk, name)); err != nil {
			t.Fatal(err)
		}
		wantLines(t, f.compare(t, exitPerson),
			"Needs a look: the license or the notice changed",
			"- "+name)
	}
}

func TestNewFilesDoNotCompile(t *testing.T) {
	f := newFolders(t)
	f.edit(t, types, "message ActorState {", "message ActorState")
	summary := f.compare(t, exitPerson)
	wantLines(t, summary, "Needs a look: the new files do not compile")
	if strings.Contains(summary, "No changes") {
		t.Errorf("the summary speaks of no changes:\n%s", summary)
	}
}

func TestSchemaCannotReadOtherFiles(t *testing.T) {
	f := newFolders(t)
	write(t, filepath.Join(f.sdk, "crates", "outside.proto"), `syntax = "proto3";`)
	f.edit(t, api, `import "sc/game/telemetry/v1/types.proto";`,
		`import "sc/game/telemetry/v1/types.proto"; import "../../outside.proto";`)
	wantLines(t, f.compare(t, exitPerson), "Needs a look: the new files do not compile")
}

func TestOnlyCommentsChanged(t *testing.T) {
	f := newFolders(t)
	f.edit(t, types, "// How the player moves", "// How the player walks")
	summary := f.compare(t, exitFine)
	wantLines(t, summary, "No changes in the telemetry schema.", "! sc/game/telemetry/v1/types.proto")
	wantNoReason(t, summary)
}

func TestHostileNames(t *testing.T) {
	f := newFolders(t)
	f.edit(t, types, "// How the player moves", "// ``` @name [a](https://example.com) ::error::")
	write(t, f.schema("sc/@name.proto"), typesText)
	write(t, f.schema("sc/run.go"), "package sc")
	write(t, f.schema(".git/hooks.proto"), typesText)
	write(t, filepath.Join(f.sdk, versionFile), "| Game version | Star Citizen Alpha @name |\n")
	summary := f.compare(t, exitPerson)
	wantLines(t, summary,
		"Needs a look: a file has an unexpected name or kind",
		"Game version: not found",
		"Left out: sc/run.go",
		"Left out: (name not shown)",
		"Left out: .git/hooks.proto")
	for _, text := range []string{"`", "@", "example.com", "::"} {
		if strings.Contains(summary, text) {
			t.Errorf("%q reached the summary:\n%s", text, summary)
		}
	}
}

func TestVeryLongNamesAreNotShown(t *testing.T) {
	f := newFolders(t)
	f.edit(t, types, "float level = 1;", "float level = 1;\n    float "+strings.Repeat("x", 500)+" = 9;")
	wantLines(t, f.compare(t, exitFine), "+ (name not shown) (float, number 9)")
}

func TestLinksAreLeftOut(t *testing.T) {
	f := newFolders(t)
	outside := filepath.Join(t.TempDir(), "outside.proto")
	write(t, outside, typesText)
	if err := os.Symlink(outside, f.schema("sc/link.proto")); err != nil {
		t.Skip("no right to make links here")
	}
	wantLines(t, f.compare(t, exitPerson),
		"Needs a look: a file has an unexpected name or kind",
		"Left out: sc/link.proto")
}

func TestLongListsAreCut(t *testing.T) {
	f := newFolders(t)
	var fields strings.Builder
	for i := range maxLines + 5 {
		fmt.Fprintf(&fields, "    float extra_%d = %d;\n", i, i+100)
	}
	f.edit(t, types, "    float level = 1;\n", fields.String())
	summary := f.compare(t, exitPerson)
	wantLines(t, summary,
		"- VehicleShields.level (float, number 1), used by the plugin",
		"and 6 more")
}

func TestBadInput(t *testing.T) {
	for name, spoil := range map[string]func(*folders){
		"no old folder":     func(f *folders) { f.repo += "-missing" },
		"no new folder":     func(f *folders) { f.sdk += "-missing" },
		"no used.txt":       func(f *folders) { f.used += "-missing" },
		"no place to write": func(f *folders) { f.summary = filepath.Join(f.summary, "missing", "summary.txt") },
		"schemas moved":     func(f *folders) { remove(t, filepath.Join(f.sdk, sdkSchemas)) },
		"unknown field":     func(f *folders) { write(t, f.used, "ActorState.unknown\n") },
		"message as field":  func(f *folders) { write(t, f.used, "ActorState\n") },
		"empty used.txt":    func(f *folders) { write(t, f.used, "\n") },
		"old does not compile": func(f *folders) {
			write(t, filepath.Join(f.repo, "proto", types), "message")
		},
	} {
		t.Run(name, func(t *testing.T) {
			f := newFolders(t)
			spoil(&f)
			if output := f.compare(t, exitFailed); !strings.HasPrefix(output, "sdkwatch: ") {
				t.Errorf("output %q", output)
			}
		})
	}
	if err := exec.Command(program, "-unknown").Run(); err == nil || err.(*exec.ExitError).ExitCode() != exitFailed {
		t.Errorf("an unknown flag ends with %v", err)
	}
}

func remove(t *testing.T, folder string) {
	t.Helper()
	if err := os.RemoveAll(folder); err != nil {
		t.Fatal(err)
	}
}
