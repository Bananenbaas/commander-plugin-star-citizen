package main

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"slices"
	"strings"
	"testing"
)

const (
	scripts     = repoRoot + "/.github/scripts"
	workflows   = repoRoot + "/.github/workflows"
	sdkURL      = "https://github.com/cig-oss/starcitizen-sdk"
	pluginName  = "owner/plugin"
	pluginURL   = "https://github.com/" + pluginName
	made        = "1111111111111111111111111111111111111111"
	generatedGo = "package pb\n"
	pullPage    = pluginURL + "/pull/7"
)

const fakeGitHubTool = `#!/usr/bin/env bash
printf '%s\n' "$*" >> "$FAKE_FOLDER/calls"
case "$1 $*" in
  *"/pulls "*) cat "$FAKE_FOLDER/pulls" ;;
  *"/issues "*) cat "$FAKE_FOLDER/issues" ;;
  "issue "*) ;;
  *) exit 1 ;;
esac
`

type bench struct {
	bash, sdk, hub, work, temp, fake string
	env                              []string
}

func newBench(t *testing.T) *bench {
	t.Helper()
	root := t.TempDir()
	b := &bench{
		bash: findBash(t),
		sdk:  filepath.Join(root, "sdk"),
		hub:  filepath.Join(root, "hub"),
		work: filepath.Join(root, "work"),
		temp: filepath.Join(root, "temp"),
		fake: filepath.Join(root, "fake"),
	}
	for _, folder := range []string{b.sdk, b.hub, b.temp} {
		if err := os.MkdirAll(folder, 0o755); err != nil {
			t.Fatal(err)
		}
	}
	write(t, filepath.Join(b.fake, "gh"), fakeGitHubTool)
	if err := os.Chmod(filepath.Join(b.fake, "gh"), 0o755); err != nil {
		t.Fatal(err)
	}
	write(t, filepath.Join(b.fake, "calls"), "")
	write(t, filepath.Join(b.fake, "pulls"), "0\n")
	write(t, filepath.Join(b.fake, "issues"), "")
	b.env = []string{
		"PATH=" + b.fake + string(os.PathListSeparator) + os.Getenv("PATH"),
		"HOME=" + root,
		"SYSTEMROOT=" + os.Getenv("SYSTEMROOT"),
		"FAKE_FOLDER=" + filepath.ToSlash(b.fake),
		"RUNNER_TEMP=" + filepath.ToSlash(b.temp),
		"GITHUB_REPOSITORY=" + pluginName,
		"GITHUB_REF_NAME=main",
		"GITHUB_RUN_ID=42",
		"GITHUB_EVENT_NAME=schedule",
		"GIT_CONFIG_NOSYSTEM=1",
		"GIT_CONFIG_COUNT=3",
		"GIT_CONFIG_KEY_0=url." + filepath.ToSlash(b.sdk) + ".insteadOf",
		"GIT_CONFIG_VALUE_0=" + sdkURL,
		"GIT_CONFIG_KEY_1=url." + filepath.ToSlash(b.hub) + ".insteadOf",
		"GIT_CONFIG_VALUE_1=" + pluginURL,
		"GIT_CONFIG_KEY_2=init.defaultBranch",
		"GIT_CONFIG_VALUE_2=main",
	}
	b.fillPlugin(t)
	return b
}

func findBash(t *testing.T) string {
	t.Helper()
	if runtime.GOOS != "windows" {
		return lookPath(t, "bash")
	}
	if os.Getenv("SC_SCRIPTS") == "" {
		t.Skip("the watch runs on Linux; SC_SCRIPTS=1 tests its scripts here too")
	}
	output, err := exec.Command(lookPath(t, "git"), "--exec-path").Output()
	if err != nil {
		t.Fatal(err)
	}
	for folder := filepath.Clean(strings.TrimSpace(string(output))); filepath.Dir(folder) != folder; folder = filepath.Dir(folder) {
		bash := filepath.Join(folder, "bin", "bash.exe")
		if _, err := os.Stat(bash); err == nil {
			return bash
		}
	}
	t.Skip("Git for Windows brings no bash here")
	return ""
}

func lookPath(t *testing.T, name string) string {
	t.Helper()
	path, err := exec.LookPath(name)
	if err != nil {
		t.Skipf("no %s here", name)
	}
	return path
}

func (b *bench) fillPlugin(t *testing.T) {
	t.Helper()
	f := newFolders(t)
	if err := os.CopyFS(b.work, os.DirFS(f.repo)); err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"sdk-check.sh", "sdk-publish.sh"} {
		write(t, filepath.Join(b.work, ".github", "scripts", name), read(t, filepath.Join(scripts, name)))
	}
	write(t, filepath.Join(b.work, "tools", "sdk", "sdkwatch", "used.txt"), usedText)
	write(t, filepath.Join(b.work, "internal", "pb", "types.pb.go"), generatedGo)
	write(t, filepath.Join(b.work, "internal", "pb", "gone.pb.go"), generatedGo)
	write(t, filepath.Join(b.work, "internal", "pb", "pb_test.go"), generatedGo)
	write(t, filepath.Join(b.work, "third_party", "cig", "README.md"),
		read(t, filepath.Join(repoRoot, "third_party", "cig", "README.md")))
	b.commitAll(t, b.work)
	b.git(t, b.hub, "init", "-q", "--bare")
	b.git(t, b.work, "push", "-q", filepath.ToSlash(b.hub), "HEAD:refs/heads/main")
	if err := os.CopyFS(b.sdk, os.DirFS(f.sdk)); err != nil {
		t.Fatal(err)
	}
}

func (b *bench) commitAll(t *testing.T, folder string) {
	t.Helper()
	b.git(t, folder, "init", "-q")
	b.git(t, folder, "add", "-A")
	b.git(t, folder, "-c", "user.name=somebody", "-c", "user.email=somebody@example.com", "commit", "-q", "-m", "Start")
}

func (b *bench) git(t *testing.T, folder string, args ...string) string {
	t.Helper()
	command := exec.Command("git", append([]string{"-c", "core.autocrlf=false"}, args...)...)
	command.Dir = folder
	command.Env = b.env
	output, err := command.CombinedOutput()
	if err != nil {
		t.Fatalf("git %s: %v\n%s", args[0], err, output)
	}
	return strings.TrimSpace(string(output))
}

func (b *bench) offerRelease(t *testing.T, tag string) (commit string) {
	t.Helper()
	b.commitAll(t, b.sdk)
	b.git(t, b.sdk, "-c", "user.name=cig", "-c", "user.email=cig@example.com", "tag", "-a", "-m", "Release", tag)
	return b.git(t, b.sdk, "rev-parse", "HEAD")
}

func (b *bench) offerTags(t *testing.T, tags ...string) {
	t.Helper()
	if _, err := os.Stat(filepath.Join(b.sdk, ".git")); err != nil {
		b.commitAll(t, b.sdk)
	}
	commit := b.git(t, b.sdk, "rev-parse", "HEAD")
	refs := "# pack-refs with: peeled fully-peeled \n"
	slices.Sort(tags)
	for _, tag := range tags {
		refs += commit + " refs/tags/" + tag + "\n"
	}
	write(t, filepath.Join(b.sdk, ".git", "packed-refs"), refs)
}

func (b *bench) try(t *testing.T, script, command string, env ...string) (output, messages string, err error) {
	t.Helper()
	run := exec.Command(b.bash, ".github/scripts/"+script, command)
	run.Dir = b.work
	run.Env = append(slices.Clone(b.env), env...)
	var out, problems strings.Builder
	run.Stdout, run.Stderr = &out, &problems
	err = run.Run()
	return out.String(), problems.String(), err
}

func (b *bench) run(t *testing.T, script, command string, env ...string) string {
	t.Helper()
	output, messages, err := b.try(t, script, command, env...)
	if err != nil {
		t.Fatalf("%s %s: %v\n%s%s", script, command, err, output, messages)
	}
	return output
}

func (b *bench) look(t *testing.T, env ...string) map[string]string {
	t.Helper()
	found := map[string]string{}
	output := b.run(t, "sdk-check.sh", "look", env...)
	if !regexp.MustCompile(`^([a-z]+=[a-z0-9.-]*\n){5}$`).MatchString(output) {
		t.Fatalf("output %q", output)
	}
	for line := range strings.Lines(output) {
		key, value, _ := strings.Cut(strings.TrimSpace(line), "=")
		found[key] = value
	}
	return found
}

func TestLookChoosesTheNewestRelease(t *testing.T) {
	b := newBench(t)
	for name, c := range map[string]struct {
		tags    []string
		work    string
		tag     string
		unusual bool
	}{
		"nothing new":              {[]string{"sc-0.9.0", "sc-1.0.0"}, "nothing", "sc-1.0.0", false},
		"numbers, not letters":     {[]string{"sc-1.9.0", "sc-1.10.0"}, "update", "sc-1.10.0", false},
		"the present one is gone":  {[]string{"sc-0.9.0"}, "nothing", "sc-1.0.0", false},
		"other tags":               {[]string{"sc-1.0.0", "v9.9.9", "scx-9.9.9"}, "nothing", "sc-1.0.0", false},
		"a preview":                {[]string{"sc-1.0.0", "sc-1.1.0-rc1"}, "nothing", "sc-1.0.0", true},
		"a preview and a release":  {[]string{"sc-1.1.0", "sc-1.2.0-rc1"}, "update", "sc-1.1.0", true},
		"no usual name at all":     {[]string{"sc-next"}, "nothing", "sc-1.0.0", true},
		"a command as a name":      {[]string{"sc-1.1.0", "sc-9.9.9;touch${IFS}broken"}, "update", "sc-1.1.0", true},
		"another command":          {[]string{"sc-1.1.0", "sc-9.9.9$(touch${IFS}broken)"}, "update", "sc-1.1.0", true},
		"a name with backticks":    {[]string{"sc-1.1.0", "sc-9.9.9`touch`@name"}, "update", "sc-1.1.0", true},
		"a tag in a folder":        {[]string{"sc-1.1.0", "zz/sc-9.9.9"}, "update", "sc-1.1.0", true},
		"a release and more":       {[]string{"sc-1.1.0", "sc-9.9.9%0Awork=update"}, "update", "sc-1.1.0", true},
		"four numbers":             {[]string{"sc-1.1.0", "sc-1.1.0.1"}, "update", "sc-1.1.0", true},
		"an older unusual one":     {[]string{"sc-1.1.0", "sc-1.0.0-rc1"}, "update", "sc-1.1.0", false},
		"a name like a git option": {[]string{"sc-1.1.0", "sc---upload-pack=touch"}, "update", "sc-1.1.0", false},
	} {
		t.Run(name, func(t *testing.T) {
			b.offerTags(t, c.tags...)
			found := b.look(t)
			if found["work"] != c.work || found["tag"] != c.tag || found["name"] != c.tag || (found["unusual"] != "") != c.unusual {
				t.Errorf("found %v", found)
			}
			if _, err := os.Stat(filepath.Join(b.work, "broken")); err == nil {
				t.Error("a name was run as a command")
			}
		})
	}
}

func TestLookFindsTheCommitBehindTheTag(t *testing.T) {
	b := newBench(t)
	commit := b.offerRelease(t, "sc-1.1.0")
	if found := b.look(t); found["commit"] != commit {
		t.Errorf("commit %q, want %q", found["commit"], commit)
	}
}

func TestLookFailsWithoutTags(t *testing.T) {
	b := newBench(t)
	b.offerTags(t, "v1.0.0")
	if output, _, err := b.try(t, "sdk-check.sh", "look"); err == nil || output != "" {
		t.Errorf("error %v, output %q", err, output)
	}
}

func TestLookLeavesKnownUpdatesAlone(t *testing.T) {
	b := newBench(t)
	b.offerTags(t, "sc-1.1.0")
	write(t, filepath.Join(b.fake, "pulls"), "1\n")
	if found := b.look(t); found["work"] != "nothing" {
		t.Errorf("a daily run with a pull request: %v", found)
	}
	byHand := "GITHUB_EVENT_NAME=workflow_dispatch"
	if found := b.look(t, byHand); found["work"] != "update" {
		t.Errorf("a run by hand with a pull request: %v", found)
	}
	if calls := read(t, filepath.Join(b.fake, "calls")); !strings.Contains(calls, "head=owner:sdk/sc-1.1.0") {
		t.Errorf("asked for %q", calls)
	}
	b.git(t, b.work, "push", "-q", filepath.ToSlash(b.hub), "HEAD:refs/heads/sdk/sc-1.1.0")
	if found := b.look(t, byHand); found["work"] != "nothing" {
		t.Errorf("a run by hand with a branch: %v", found)
	}
}

func TestLookSimulatesWithThePresentRelease(t *testing.T) {
	b := newBench(t)
	b.offerTags(t, "sc-1.0.0", "sc-1.1.0", "sc-next")
	simulate := []string{"GITHUB_EVENT_NAME=workflow_dispatch", "SIMULATE=true"}
	want := map[string]string{"work": "update", "name": "simulated", "tag": "sc-1.0.0", "unusual": ""}
	found := b.look(t, simulate...)
	for key, value := range want {
		if found[key] != value {
			t.Errorf("%s = %q, want %q", key, found[key], value)
		}
	}
	b.git(t, b.work, "push", "-q", filepath.ToSlash(b.hub), "HEAD:refs/heads/sdk/simulated")
	if found := b.look(t, simulate...); found["work"] != "nothing" {
		t.Errorf("with the branch of the last test: %v", found)
	}
	b.git(t, b.hub, "branch", "-D", "sdk/simulated")
	if found := b.look(t, simulate...); found["work"] != "update" {
		t.Errorf("after deleting the branch: %v", found)
	}
}

func TestFetchRefusesATagThatMoved(t *testing.T) {
	b := newBench(t)
	b.offerRelease(t, "sc-1.1.0")
	if _, messages, err := b.try(t, "sdk-check.sh", "fetch", "TAG=sc-1.1.0", "COMMIT="+made); err == nil {
		t.Errorf("no error: %s", messages)
	}
}

func TestSimulationFitsThePresentSchemas(t *testing.T) {
	b := newBench(t)
	present := read(t, filepath.Join(repoRoot, "proto", types))
	write(t, filepath.Join(b.sdk, sdkSchemas, types), present)
	commit := b.offerRelease(t, "sc-1.0.0")
	b.run(t, "sdk-check.sh", "fetch", "TAG=sc-1.0.0", "COMMIT="+commit, "SIMULATE=true")
	simulated := read(t, filepath.Join(b.temp, "sdk", sdkSchemas, types))
	if want := strings.Replace(present, "uint32 crime_stat = 8;", "float simulated_field = 1000;", 1); simulated != want || simulated == present {
		t.Error("the simulation did not replace one field")
	}
	if !strings.Contains(read(t, "used.txt"), "ActorState.crime_stat\n") {
		t.Error("the plugin does not use the field that the simulation removes")
	}
}

type update struct {
	*bench
	names []string
}

func (b *bench) names(name, tag, commit string) []string {
	return []string{"NAME=" + name, "TAG=" + tag, "COMMIT=" + commit, "WORK=update", "CHECK=success", "UNUSUAL="}
}

var allPassed = []string{"GENERATE=success", "VET=success", "TEST=success", "TOOLS=success", "BUILD=success"}

func (b *bench) check(t *testing.T, outcomes []string) update {
	t.Helper()
	commit := b.offerRelease(t, "sc-1.1.0")
	names := b.names("sc-1.1.0", "sc-1.1.0", commit)
	b.run(t, "sdk-check.sh", "fetch", names...)
	copyProgram(t, filepath.Join(b.temp, "sdkwatch"))
	b.run(t, "sdk-check.sh", "compare", names...)
	b.run(t, "sdk-check.sh", "copy", names...)
	b.run(t, "sdk-check.sh", "collect", append(names, outcomes...)...)
	b.git(t, b.work, "reset", "-q", "--hard")
	b.git(t, b.work, "clean", "-q", "-d", "-f")
	return update{b, names}
}

func copyProgram(t *testing.T, target string) {
	t.Helper()
	binary, err := os.ReadFile(program)
	if err == nil {
		err = os.WriteFile(target, binary, 0o755)
	}
	if err != nil {
		t.Fatal(err)
	}
}

func (u update) file(name string) string { return filepath.Join(u.temp, "update", name) }

func (u update) text(t *testing.T, name string) string {
	t.Helper()
	return read(t, filepath.Join(u.temp, "texts", name))
}

func (u update) issues(t *testing.T, prepare, push, pull string) []string {
	t.Helper()
	u.run(t, "sdk-publish.sh", "issues", append(u.names, "PREPARE="+prepare, "PUSH="+push, "PULL="+pull)...)
	entries, err := os.ReadDir(filepath.Join(u.temp, "texts", "issues"))
	if err != nil {
		t.Fatal(err)
	}
	var names []string
	for _, entry := range entries {
		names = append(names, entry.Name())
	}
	return names
}

func (b *bench) editSchema(t *testing.T, old, new string) {
	t.Helper()
	file := filepath.Join(b.sdk, sdkSchemas, types)
	write(t, file, strings.Replace(read(t, file), old, new, 1))
}

func TestUpdateIsCommittedForThePullRequest(t *testing.T) {
	b := newBench(t)
	b.editSchema(t, "float level = 1;", "float level = 1;\n    float shield_heat = 3;")
	u := b.check(t, allPassed)
	if err := os.Remove(u.file("internal/pb/gone.pb.go")); err != nil {
		t.Fatal(err)
	}
	u.run(t, "sdk-publish.sh", "prepare", u.names...)

	changes := u.git(t, u.work, "show", "--no-renames", "--name-status", "--format=%an <%ae>%n%B", "HEAD")
	want := `github-actions[bot] <41898282+github-actions[bot]@users.noreply.github.com>
Update the files from CIG's SDK to sc-1.1.0


D	internal/pb/gone.pb.go
M	proto/SDK_TAG
M	proto/sc/game/telemetry/v1/types.proto
M	third_party/cig/README.md`
	if changes != want {
		t.Errorf("the commit holds\n%s\nwant\n%s", changes, want)
	}
	if branch := u.git(t, u.work, "branch", "--show-current"); branch != "sdk/sc-1.1.0" {
		t.Errorf("branch %q", branch)
	}
	source := read(t, filepath.Join(u.work, "third_party", "cig", "README.md"))
	commit := u.git(t, u.sdk, "rev-parse", "HEAD")
	wantLines(t, source, "- Tag: `sc-1.1.0`", "- Commit: `"+commit+"`")
	if title := u.text(t, "pull-title"); title != "CIG's SDK sc-1.1.0: telemetry schema changed\n" {
		t.Errorf("title %q", title)
	}
	wantBody := `Click "Approve workflows to run": the Windows tests have not run yet.

CIG published [sc-1.1.0](https://github.com/cig-oss/starcitizen-sdk/releases/tag/sc-1.1.0) of its Star Citizen SDK.

## What changed

` + "```diff" + `
Game version: Alpha 5.1.0

Telemetry schema:
+ VehicleShields.shield_heat (float, number 3)

Files:
! sc/game/telemetry/v1/types.proto
` + "```" + `

## Results on Linux

| Step | Result |
|---|---|
| Generate the Go code | passed |
| Vet the plugin | passed |
| Test the plugin | passed |
| Test the tools | passed |
| Build for Windows | passed |

[Log of the run](https://github.com/owner/plugin/actions/runs/42)

## What to do

If the changes look right and the Windows tests pass, merge this.
To skip this release, close this pull request. The watch then leaves sc-1.1.0 alone.
`
	if body := u.text(t, "pull-body.md"); body != wantBody {
		t.Errorf("body\n%s", body)
	}
	if issues := u.issues(t, "success", "success", "success"); len(issues) != 0 {
		t.Errorf("issues %v", issues)
	}
}

func TestOnlyTheTagChanges(t *testing.T) {
	u := newBench(t).check(t, allPassed)
	u.run(t, "sdk-publish.sh", "prepare", u.names...)
	if title := u.text(t, "pull-title"); title != "CIG's SDK sc-1.1.0: no changes in the telemetry schema\n" {
		t.Errorf("title %q", title)
	}
	changed := u.git(t, u.work, "show", "--name-only", "--format=", "HEAD")
	if changed != "proto/SDK_TAG\nthird_party/cig/README.md" {
		t.Errorf("changed %q", changed)
	}
}

func TestOnlySchemasAreCopied(t *testing.T) {
	b := newBench(t)
	schemas := filepath.Join(b.sdk, sdkSchemas)
	if err := os.Remove(filepath.Join(schemas, api)); err != nil {
		t.Fatal(err)
	}
	write(t, filepath.Join(schemas, "sc/v2/new.proto"), `syntax = "proto3"; package sc.v2;`)
	for _, name := range []string{"run.go", "sc/run_test.go", ".gitattributes", "sc/@name.proto", "sc/$(touch broken).proto", "sc/a b.proto", ".hidden/x.proto", "SDK_TAG"} {
		write(t, filepath.Join(schemas, name), typesText)
	}
	link := runtime.GOOS != "windows"
	if link {
		if err := os.Symlink("types.proto", filepath.Join(schemas, "sc/game/telemetry/v1/link.proto")); err != nil {
			t.Fatal(err)
		}
	}
	u := b.check(t, allPassed)
	u.run(t, "sdk-publish.sh", "prepare", u.names...)
	held := u.git(t, u.work, "ls-tree", "-r", "--name-only", "HEAD", "proto")
	if want := "proto/README.md\nproto/SDK_TAG\nproto/sc/game/telemetry/v1/types.proto\nproto/sc/v2/new.proto"; held != want {
		t.Errorf("proto holds\n%s", held)
	}
	if tag := read(t, filepath.Join(u.work, "proto", "SDK_TAG")); tag != "sc-1.1.0\n" {
		t.Errorf("SDK_TAG %q", tag)
	}
	summary := read(t, u.file("summary.txt"))
	if strings.Contains(summary, "Left out: sc/game/telemetry/v1/link.proto") != link {
		t.Errorf("link made: %v, summary\n%s", link, summary)
	}
}

func TestPrepareRefusesTooMuchTogether(t *testing.T) {
	u := newBench(t).check(t, allPassed)
	for i := range 5 {
		write(t, u.file(fmt.Sprintf("proto/big%d.proto", i)), strings.Repeat("x", 4<<20))
	}
	if _, _, err := u.try(t, "sdk-publish.sh", "prepare", u.names...); err == nil {
		t.Error("accepted")
	}
}

func TestPrepareRefusesWhatItDoesNotKnow(t *testing.T) {
	u := newBench(t).check(t, allPassed)
	before := u.git(t, u.work, "rev-parse", "HEAD")
	good := filepath.Join(u.temp, "good")
	if err := os.Rename(u.file(""), good); err != nil {
		t.Fatal(err)
	}
	outcomes := "compare=0\ngenerate=success\nvet=success\ntest=success\ntools=success\nbuild=success\n"
	for _, c := range []struct{ name, file, text string }{
		{"a program in proto", "proto/run.go", "package proto"},
		{"a test beside the generated code", "internal/pb/evil_test.go", "package pb"},
		{"generated code in a folder", "internal/pb/sub/evil.pb.go", "package pb"},
		{"a workflow", ".github/workflows/evil.yml", "on: push"},
		{"git settings", "proto/.gitattributes", "* filter=evil"},
		{"a schema elsewhere", "types.proto", ""},
		{"a strange name", "proto/a b.proto", ""},
		{"our own page", "third_party/cig/README.md", ""},
		{"another tag", "proto/SDK_TAG", "sc-9.9.9\n"},
		{"two tags", "proto/SDK_TAG", "sc-1.1.0\nsc-1.1.0\n"},
		{"a big file", "proto/big.proto", strings.Repeat("x", 5<<20)},
		{"no summary", "summary.txt", ""},
		{"a long summary", "summary.txt", strings.Repeat("+ a\n", 20_000)},
		{"the end of the code block", "summary.txt", "```\n"},
		{"a name in the summary", "summary.txt", "+ @name\n"},
		{"a link in the summary", "summary.txt", "+ [a](b)\n"},
		{"a control character", "summary.txt", "+ a\x1b\n"},
		{"a zero byte", "summary.txt", "+ a\x00b\n"},
		{"a carriage return", "summary.txt", "+ a\r\n"},
		{"no outcomes", "outcomes.txt", ""},
		{"an unknown outcome", "outcomes.txt", strings.Replace(outcomes, "vet=success", "vet=fine", 1)},
		{"an outcome too many", "outcomes.txt", outcomes + "vet=failure\n"},
		{"another exit code", "outcomes.txt", strings.Replace(outcomes, "compare=0", "compare=1", 1)},
	} {
		t.Run(c.name, func(t *testing.T) {
			remove(t, u.file(""))
			if err := os.CopyFS(u.file(""), os.DirFS(good)); err != nil {
				t.Fatal(err)
			}
			write(t, u.file(c.file), c.text)
			if _, _, err := u.try(t, "sdk-publish.sh", "prepare", u.names...); err == nil {
				t.Error("accepted")
			}
			if after := u.git(t, u.work, "rev-parse", "HEAD"); after != before {
				t.Error("something was committed")
			}
			if state := u.git(t, u.work, "status", "--porcelain"); state != "" {
				t.Errorf("the repo changed:\n%s", state)
			}
			if issues := u.issues(t, "failure", "skipped", "skipped"); !slices.Equal(issues, []string{"not-published"}) {
				t.Errorf("issues %v", issues)
			}
		})
	}
}

func TestPrepareRefusesStrangeNames(t *testing.T) {
	u := newBench(t).check(t, allPassed)
	for _, names := range [][]string{
		u.bench.names("main", "sc-1.1.0", made),
		u.bench.names("sc-1.2.0", "sc-1.1.0", made),
		u.bench.names("sc-1.1.0/x", "sc-1.1.0/x", made),
		u.bench.names("sc-1.1.0", "sc-1.1.0", "main"),
	} {
		if _, _, err := u.try(t, "sdk-publish.sh", "prepare", names...); err == nil {
			t.Errorf("accepted %q", names)
		}
	}
}

func TestIssueWhenAPersonIsNeeded(t *testing.T) {
	b := newBench(t)
	b.editSchema(t, "    float level = 1;\n", "")
	u := b.check(t, []string{"GENERATE=success", "VET=failure", "TEST=skipped", "TOOLS=success", "BUILD=success"})
	u.run(t, "sdk-publish.sh", "prepare", u.names...)
	write(t, filepath.Join(u.temp, "texts", "pull-page"), pullPage+"\n")
	if issues := u.issues(t, "success", "success", "success"); !slices.Equal(issues, []string{"needs-look"}) {
		t.Fatalf("issues %v", issues)
	}
	if title := u.text(t, "issues/needs-look/title"); title != "CIG's SDK sc-1.1.0 needs a look: a field the plugin uses is gone\n" {
		t.Errorf("title %q", title)
	}
	wantLines(t, u.text(t, "issues/needs-look/body.md"),
		"- a field the plugin uses is gone",
		`- the step "Vet the plugin" did not pass`,
		`- the step "Test the plugin" did not pass`,
		"**What to do:** [open the pull request]("+pullPage+"), adapt the code on the branch `sdk/sc-1.1.0` where needed, and merge it. Then close this issue. [The log of the run](https://github.com/owner/plugin/actions/runs/42) has the details.")
	wantLines(t, u.text(t, "pull-body.md"),
		"| Vet the plugin | failed |",
		"| Test the plugin | did not run |",
		"This needs work first. Adapt the code on the branch `sdk/sc-1.1.0`, then merge.")
}

func TestIssueWhenAStepFailed(t *testing.T) {
	u := newBench(t).check(t, []string{"GENERATE=failure", "VET=success", "TEST=success", "TOOLS=success", "BUILD=success"})
	u.run(t, "sdk-publish.sh", "prepare", u.names...)
	write(t, filepath.Join(u.temp, "texts", "pull-page"), pullPage+"\n")
	u.issues(t, "success", "success", "success")
	if title := u.text(t, "issues/needs-look/title"); title != "CIG's SDK sc-1.1.0 needs a look: the step \"Generate the Go code\" did not pass\n" {
		t.Errorf("title %q", title)
	}
}

func TestIssueWhenThePullRequestFails(t *testing.T) {
	u := newBench(t).check(t, allPassed)
	u.run(t, "sdk-publish.sh", "prepare", u.names...)
	if issues := u.issues(t, "success", "success", "failure"); !slices.Equal(issues, []string{"needs-look"}) {
		t.Fatalf("issues %v", issues)
	}
	if title := u.text(t, "issues/needs-look/title"); title != "CIG's SDK sc-1.1.0 needs a look: the pull request could not be made\n" {
		t.Errorf("title %q", title)
	}
	link := "[make the pull request by hand](https://github.com/owner/plugin/compare/main...sdk/sc-1.1.0?expand=1)"
	if body := u.text(t, "issues/needs-look/body.md"); !strings.Contains(body, link) {
		t.Errorf("body\n%s", body)
	}
}

func TestIssueWhenThePushFails(t *testing.T) {
	u := newBench(t).check(t, allPassed)
	u.run(t, "sdk-publish.sh", "prepare", u.names...)
	if issues := u.issues(t, "success", "failure", "skipped"); !slices.Equal(issues, []string{"not-published"}) {
		t.Fatalf("issues %v", issues)
	}
	if title := u.text(t, "issues/not-published/title"); title != "CIG's SDK sc-1.1.0 needs a look: the branch could not be pushed\n" {
		t.Errorf("title %q", title)
	}
}

func TestSimulatedTextsSayTest(t *testing.T) {
	b := newBench(t)
	b.editSchema(t, "    float level = 1;\n", "")
	u := b.check(t, allPassed)
	names := append(u.names, "NAME=simulated")
	u.run(t, "sdk-publish.sh", "prepare", names...)
	if title := u.text(t, "pull-title"); title != "[Test] CIG's SDK simulated: telemetry schema changed\n" {
		t.Errorf("title %q", title)
	}
	wantLines(t, u.text(t, "pull-body.md"), "Don't merge this. Close it and delete the branch `sdk/simulated`.")
	write(t, filepath.Join(u.temp, "texts", "pull-page"), pullPage+"\n")
	update{u.bench, names}.issues(t, "success", "success", "success")
	if title := u.text(t, "issues/needs-look/title"); title != "[Test] CIG's SDK simulated needs a look: a field the plugin uses is gone\n" {
		t.Errorf("title %q", title)
	}
}

func TestIssuesWithoutAnUpdate(t *testing.T) {
	for name, c := range map[string]struct {
		check, unusual string
		want           []string
	}{
		"nothing":                  {"success", "", nil},
		"check failed":             {"failure", "", []string{"check-failed"}},
		"check timed out":          {"cancelled", "", []string{"check-failed"}},
		"unusual tag":              {"success", made, []string{"unusual-tag"}},
		"unusual tag, then failed": {"failure", made, []string{"check-failed", "unusual-tag"}},
	} {
		t.Run(name, func(t *testing.T) {
			b := newBench(t)
			u := update{b, []string{"CHECK=" + c.check, "UNUSUAL=" + c.unusual, "WORK=nothing", "NAME=", "TAG=", "COMMIT="}}
			if issues := u.issues(t, "", "", ""); !slices.Equal(issues, c.want) {
				t.Errorf("issues %v, want %v", issues, c.want)
			}
		})
	}
}

func TestAnIssueIsOpenedOnce(t *testing.T) {
	b := newBench(t)
	u := update{b, []string{"CHECK=failure", "UNUSUAL=" + made, "WORK=", "NAME=", "TAG=", "COMMIT="}}
	u.issues(t, "", "", "")
	write(t, filepath.Join(b.fake, "issues"), u.text(t, "issues/unusual-tag/title"))
	b.run(t, "sdk-publish.sh", "open-issues")
	var opened, asked []string
	for line := range strings.Lines(read(t, filepath.Join(b.fake, "calls"))) {
		switch {
		case strings.HasPrefix(line, "issue create "):
			opened = append(opened, line)
		case strings.Contains(line, "/issues "):
			asked = append(asked, regexp.MustCompile(`state=\w+`).FindString(line))
		}
	}
	if len(opened) != 1 || !strings.Contains(opened[0], "--title The SDK watch could not check for a new release ") {
		t.Errorf("opened %q", opened)
	}
	if !slices.Equal(asked, []string{"state=open", "state=all"}) {
		t.Errorf("asked %q", asked)
	}
}

func TestIssuesAreNotOpenedWhenTheListCannotBeRead(t *testing.T) {
	b := newBench(t)
	u := update{b, []string{"CHECK=failure", "UNUSUAL=", "WORK=", "NAME=", "TAG=", "COMMIT="}}
	u.issues(t, "", "", "")
	if err := os.Remove(filepath.Join(b.fake, "issues")); err != nil {
		t.Fatal(err)
	}
	if _, _, err := b.try(t, "sdk-publish.sh", "open-issues"); err == nil {
		t.Error("no error")
	}
	if calls := read(t, filepath.Join(b.fake, "calls")); strings.Contains(calls, "issue create") {
		t.Errorf("calls\n%s", calls)
	}
}

func TestWorkflowsKeepOutsideValuesOutOfCommands(t *testing.T) {
	files, err := filepath.Glob(workflows + "/*.yml")
	if err != nil || len(files) == 0 {
		t.Fatalf("%v, files %v", err, files)
	}
	setting := regexp.MustCompile(`^ *(- )?([A-Za-z_-]+): (\$\{\{ [^{}]+ \}\}\S*|[^$]*)$`)
	pinned := regexp.MustCompile(`^actions/[a-z-]+@[0-9a-f]{40}$`)
	for _, file := range files {
		for number, line := range strings.Split(read(t, file), "\n") {
			place := fmt.Sprintf("%s:%d", filepath.Base(file), number+1)
			match := setting.FindStringSubmatch(strings.TrimRight(line, "\r"))
			if strings.Contains(line, "${{") && (match == nil || match[2] == "run") {
				t.Errorf("%s: a value goes straight into a command: %s", place, line)
			}
			if match != nil && match[2] == "uses" && !pinned.MatchString(match[3]) {
				t.Errorf("%s: not pinned by commit: %s", place, match[3])
			}
		}
	}
}
