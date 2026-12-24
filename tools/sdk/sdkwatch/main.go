package main

import (
	"bufio"
	"bytes"
	"cmp"
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"io/fs"
	"maps"
	"os"
	"path"
	"regexp"
	"slices"
	"strings"

	"github.com/bufbuild/protocompile"
	"google.golang.org/protobuf/reflect/protoreflect"
)

const (
	exitFine   = 0
	exitFailed = 1
	exitPerson = 3
)

const (
	repoSchemas  = "proto"
	repoLicenses = "third_party/cig"
	sdkSchemas   = "crates/sc-telemetry-proto/proto"
	sdkLicenses  = "."
	versionFile  = "SDK_VERSION.md"
	homePackage  = "sc.game.telemetry.v1"
)

const (
	maxLines      = 200
	maxNameLength = 100
	nameNotShown  = "(name not shown)"
	reasonPrefix  = "Needs a look: "
)

const (
	reasonNotCompiled  = "the new files do not compile"
	reasonUsedGone     = "a field the plugin uses is gone"
	reasonUsedChanged  = "a field the plugin uses changed"
	reasonLicense      = "the license or the notice changed"
	reasonFileRemoved  = "a file was removed"
	reasonFileAdded    = "a file was added"
	reasonFileLeftOut  = "a file has an unexpected name or kind"
	schemaIsTheSame    = "No changes in the telemetry schema."
	schemaNotCompared  = "The telemetry schema could not be compared."
	usedMark           = ", used by the plugin"
	removed            = "- "
	added              = "+ "
	changed            = "! "
	gameVersionUnknown = "not found"
)

const (
	kindMessage = "message"
	kindEnum    = "enum"
	kindService = "service"
	kindField   = "field"
	kindValue   = "value"
	kindMethod  = "method"
)

var (
	licenseFiles = []string{"LICENSE", "NOTICE"}
	schemaName   = regexp.MustCompile(`^([A-Za-z0-9_]+/)*[A-Za-z0-9_]+\.proto$`)
	plainName    = regexp.MustCompile(`^[A-Za-z0-9_./]+$`)
	gameVersion  = regexp.MustCompile(`(?m)^\| Game version \| Star Citizen (Alpha [0-9]{1,4}(?:\.[0-9]{1,4}){1,3}) \|\r?$`)
)

type item struct{ kind, detail string }

type release struct {
	schemas  map[string][]byte
	leftOut  []string
	licenses map[string][]byte
	items    map[string]item
	compiled bool
	game     string
}

type report struct {
	reasons  []string
	schema   []string
	files    []string
	licenses []string
	leftOut  []string
	compared bool
	game     string
}

func main() {
	person, err := run(os.Args[1:])
	switch {
	case err != nil:
		fmt.Fprintln(os.Stderr, "sdkwatch:", err)
		os.Exit(exitFailed)
	case person:
		os.Exit(exitPerson)
	}
	os.Exit(exitFine)
}

func run(args []string) (person bool, err error) {
	flags := flag.NewFlagSet("sdkwatch", flag.ContinueOnError)
	flags.SetOutput(io.Discard)
	oldFolder := flags.String("old", "", "folder of the plugin's repo")
	newFolder := flags.String("new", "", "folder of the new SDK")
	usedFile := flags.String("used", "", "file with the fields the plugin uses")
	summaryFile := flags.String("out", "", "file for the summary")
	if err := flags.Parse(args); err != nil {
		return false, err
	}
	present, err := loadRepo(*oldFolder)
	if err != nil {
		return false, err
	}
	used, err := readUsed(*usedFile, present.items)
	if err != nil {
		return false, err
	}
	next, err := loadSDK(*newFolder)
	if err != nil {
		return false, err
	}
	r := compare(present, next, used)
	return len(r.reasons) > 0, os.WriteFile(*summaryFile, []byte(r.text()), 0o644)
}

func loadRepo(folder string) (*release, error) {
	r, err := load(folder, repoSchemas, repoLicenses)
	if err != nil {
		return nil, err
	}
	if !r.compiled || len(r.schemas) == 0 {
		return nil, errors.New("the repo's own schemas do not compile")
	}
	return r, nil
}

func loadSDK(folder string) (*release, error) { return load(folder, sdkSchemas, sdkLicenses) }

func load(folder, schemas, licenses string) (*release, error) {
	root, err := os.OpenRoot(folder)
	if err != nil {
		return nil, err
	}
	defer root.Close()
	r := &release{schemas: map[string][]byte{}, licenses: map[string][]byte{}, game: gameVersionUnknown}
	if err := r.readSchemas(root, schemas); err != nil {
		return nil, err
	}
	for _, name := range licenseFiles {
		if text, ok := readRegular(root, path.Join(licenses, name)); ok {
			r.licenses[name] = text
		}
	}
	if text, ok := readRegular(root, versionFile); ok {
		if match := gameVersion.FindSubmatch(text); match != nil {
			r.game = string(match[1])
		}
	}
	r.items, r.compiled = compile(r.schemas)
	return r, nil
}

func (r *release) readSchemas(root *os.Root, folder string) error {
	return fs.WalkDir(root.FS(), folder, func(name string, entry fs.DirEntry, err error) error {
		if err != nil || entry.IsDir() {
			return err
		}
		short := strings.TrimPrefix(name, folder+"/")
		if !entry.Type().IsRegular() || !schemaName.MatchString(short) {
			r.leftOut = append(r.leftOut, short)
			return nil
		}
		text, err := root.ReadFile(name)
		r.schemas[short] = text
		return err
	})
}

func readRegular(root *os.Root, name string) ([]byte, bool) {
	info, err := root.Lstat(name)
	if err != nil || !info.Mode().IsRegular() {
		return nil, false
	}
	text, err := root.ReadFile(name)
	return text, err == nil
}

func compile(schemas map[string][]byte) (items map[string]item, ok bool) {
	onlyTheseFiles := func(name string) (io.ReadCloser, error) {
		text, ok := schemas[name]
		if !ok {
			return nil, fs.ErrNotExist
		}
		return io.NopCloser(bytes.NewReader(text)), nil
	}
	compiler := protocompile.Compiler{
		Resolver: protocompile.WithStandardImports(&protocompile.SourceResolver{Accessor: onlyTheseFiles}),
	}
	files, err := compiler.Compile(context.Background(), slices.Sorted(maps.Keys(schemas))...)
	if err != nil {
		return nil, false
	}
	items = map[string]item{}
	for _, file := range files {
		addMessages(items, file.Messages())
		addEnums(items, file.Enums())
		addServices(items, file.Services())
	}
	return items, true
}

func addMessages(items map[string]item, messages protoreflect.MessageDescriptors) {
	for i := range messages.Len() {
		message := messages.Get(i)
		if message.IsMapEntry() {
			continue
		}
		name := shortName(message)
		items[name] = item{kind: kindMessage}
		fields := message.Fields()
		for j := range fields.Len() {
			field := fields.Get(j)
			items[name+"."+string(field.Name())] = item{kindField, fieldDetail(field)}
		}
		addMessages(items, message.Messages())
		addEnums(items, message.Enums())
	}
}

func addEnums(items map[string]item, enums protoreflect.EnumDescriptors) {
	for i := range enums.Len() {
		name := shortName(enums.Get(i))
		items[name] = item{kind: kindEnum}
		values := enums.Get(i).Values()
		for j := range values.Len() {
			value := values.Get(j)
			items[name+"."+string(value.Name())] = item{kindValue, fmt.Sprintf("number %d", value.Number())}
		}
	}
}

func addServices(items map[string]item, services protoreflect.ServiceDescriptors) {
	for i := range services.Len() {
		name := shortName(services.Get(i))
		items[name] = item{kind: kindService}
		methods := services.Get(i).Methods()
		for j := range methods.Len() {
			method := methods.Get(j)
			items[name+"."+string(method.Name())] = item{kindMethod, methodDetail(method)}
		}
	}
}

func shortName(d protoreflect.Descriptor) string {
	return strings.TrimPrefix(string(d.FullName()), homePackage+".")
}

func fieldDetail(field protoreflect.FieldDescriptor) string {
	label := ""
	switch {
	case field.IsMap():
		return fmt.Sprintf("map of %s to %s, number %d", typeName(field.MapKey()), typeName(field.MapValue()), field.Number())
	case field.IsList():
		label = "repeated "
	case field.HasOptionalKeyword():
		label = "optional "
	}
	return fmt.Sprintf("%s%s, number %d", label, typeName(field), field.Number())
}

func typeName(field protoreflect.FieldDescriptor) string {
	switch {
	case field.Message() != nil:
		return shown(shortName(field.Message()))
	case field.Enum() != nil:
		return shown(shortName(field.Enum()))
	}
	return field.Kind().String()
}

func methodDetail(method protoreflect.MethodDescriptor) string {
	side := func(message protoreflect.MessageDescriptor, streams bool) string {
		if streams {
			return "stream of " + shown(shortName(message))
		}
		return shown(shortName(message))
	}
	return side(method.Input(), method.IsStreamingClient()) + " to " + side(method.Output(), method.IsStreamingServer())
}

func readUsed(file string, items map[string]item) (map[string]bool, error) {
	text, err := os.ReadFile(file)
	if err != nil {
		return nil, err
	}
	used := map[string]bool{}
	for lines := bufio.NewScanner(bytes.NewReader(text)); lines.Scan(); {
		name := strings.TrimSpace(lines.Text())
		if name == "" {
			continue
		}
		if items[name].kind != kindField {
			return nil, fmt.Errorf("the present schema has no field %q", name)
		}
		used[name] = true
	}
	if len(used) == 0 {
		return nil, errors.New("the list of used fields is empty")
	}
	return used, nil
}

func compare(present, next *release, used map[string]bool) *report {
	r := &report{compared: next.compiled, game: next.game}
	if next.compiled {
		r.compareItems(present.items, next.items, used)
	} else {
		r.needsLook(reasonNotCompiled)
	}
	r.licenses = compareFiles(present.licenses, next.licenses)
	if len(r.licenses) > 0 {
		r.needsLook(reasonLicense)
	}
	r.files = compareFiles(present.schemas, next.schemas)
	if slices.ContainsFunc(r.files, startsWith(removed)) {
		r.needsLook(reasonFileRemoved)
	}
	if slices.ContainsFunc(r.files, startsWith(added)) {
		r.needsLook(reasonFileAdded)
	}
	for _, name := range next.leftOut {
		r.leftOut = append(r.leftOut, "Left out: "+shown(name))
	}
	if len(r.leftOut) > 0 {
		r.needsLook(reasonFileLeftOut)
	}
	return r
}

func (r *report) needsLook(reason string) {
	if !slices.Contains(r.reasons, reason) {
		r.reasons = append(r.reasons, reason)
	}
}

func (r *report) compareItems(present, next map[string]item, used map[string]bool) {
	names := namesInEither(present, next)
	slices.SortStableFunc(names, func(a, b string) int { return cmp.Compare(rank(used[a]), rank(used[b])) })
	var usedChanged bool
	for _, name := range names {
		before, was := present[name]
		after, is := next[name]
		mark := ""
		if used[name] {
			mark = usedMark
		}
		switch {
		case !was:
			r.schema = append(r.schema, added+after.line(name))
		case !is:
			r.schema = append(r.schema, removed+before.line(name)+mark)
			if used[name] {
				r.needsLook(reasonUsedGone)
			}
		case before != after:
			r.schema = append(r.schema, changed+before.line(name)+" is now "+after.shownDetail()+mark)
			usedChanged = usedChanged || used[name]
		}
	}
	if usedChanged {
		r.needsLook(reasonUsedChanged)
	}
}

func rank(used bool) int {
	if used {
		return 0
	}
	return 1
}

func (i item) line(name string) string {
	if i.detail == "" {
		return i.kind + " " + shown(name)
	}
	return shown(name) + " " + i.shownDetail()
}

func (i item) shownDetail() string {
	if i.detail == "" {
		return i.kind
	}
	return "(" + i.detail + ")"
}

func compareFiles(present, next map[string][]byte) []string {
	var lines []string
	for _, name := range namesInEither(present, next) {
		before, was := present[name]
		after, is := next[name]
		switch {
		case !was:
			lines = append(lines, added+shown(name))
		case !is:
			lines = append(lines, removed+shown(name))
		case !bytes.Equal(before, after):
			lines = append(lines, changed+shown(name))
		}
	}
	return lines
}

func (r *report) text() string {
	var b strings.Builder
	for _, reason := range r.reasons {
		fmt.Fprintln(&b, reasonPrefix+reason)
	}
	fmt.Fprintln(&b, "Game version: "+r.game)
	switch {
	case !r.compared:
		fmt.Fprintln(&b, "\n"+schemaNotCompared)
	case len(r.schema) == 0:
		fmt.Fprintln(&b, "\n"+schemaIsTheSame)
	default:
		section(&b, "Telemetry schema:", r.schema)
	}
	section(&b, "Files:", append(r.files, r.leftOut...))
	section(&b, "License and notice:", r.licenses)
	return b.String()
}

func section(b *strings.Builder, title string, lines []string) {
	if len(lines) == 0 {
		return
	}
	fmt.Fprintln(b, "\n"+title)
	for _, line := range lines[:min(len(lines), maxLines)] {
		fmt.Fprintln(b, line)
	}
	if more := len(lines) - maxLines; more > 0 {
		fmt.Fprintf(b, "and %d more\n", more)
	}
}

func shown(name string) string {
	if len(name) > maxNameLength || !plainName.MatchString(name) {
		return nameNotShown
	}
	return name
}

func startsWith(prefix string) func(string) bool {
	return func(line string) bool { return strings.HasPrefix(line, prefix) }
}

func namesInEither[V any](a, b map[string]V) []string {
	names := slices.AppendSeq(slices.Collect(maps.Keys(a)), maps.Keys(b))
	slices.Sort(names)
	return slices.Compact(names)
}
