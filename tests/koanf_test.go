package koanf_test

import (
	encjson "encoding/json"
	"errors"
	"flag"
	"fmt"
	"log"
	"maps"
	"regexp"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/knadh/koanf/parsers/dotenv"
	"github.com/knadh/koanf/parsers/hcl"
	"github.com/knadh/koanf/parsers/hjson"
	"github.com/knadh/koanf/parsers/json"
	"github.com/knadh/koanf/parsers/toml"
	"github.com/knadh/koanf/parsers/yaml"
	"github.com/knadh/koanf/providers/basicflag"
	"github.com/knadh/koanf/providers/confmap"
	"github.com/knadh/koanf/providers/env/v2"
	"github.com/knadh/koanf/providers/file"
	"github.com/knadh/koanf/providers/posflag"
	"github.com/knadh/koanf/providers/rawbytes"
	"github.com/knadh/koanf/v2"
	"github.com/spf13/pflag"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const (
	delim = "."

	mockDir    = "../mock"
	mockJSON   = mockDir + "/mock.json"
	mockYAML   = mockDir + "/mock.yml"
	mockTOML   = mockDir + "/mock.toml"
	mockHCL    = mockDir + "/mock.hcl"
	mockProp   = mockDir + "/mock.prop"
	mockDotEnv = mockDir + "/mock.env"
	mockHJSON  = mockDir + "/mock.hjson"
)

// Ordered list of fields in the 'flat' test confs.
var flatTestKeys = []string{
	"COMMENT",
	"MORE",
	"MiXeD",
	"UPPER",
	"empty",
	"lower",
	"quotedSpecial",
}

var flatTestKeyMap = map[string][]string{
	"COMMENT":       {"COMMENT"},
	"MORE":          {"MORE"},
	"MiXeD":         {"MiXeD"},
	"UPPER":         {"UPPER"},
	"empty":         {"empty"},
	"lower":         {"lower"},
	"quotedSpecial": {"quotedSpecial"},
}

var flatTestAll = `COMMENT -> AFTER
MORE -> vars
MiXeD -> CaSe
UPPER -> CASE
empty -> 
lower -> case
quotedSpecial -> j18120734xn2&*@#*&R#d1j23d*(*)`

// Ordered list of fields in the test confs.
var testKeys = []string{
	"bools",
	"duration",
	"empty",
	"intbools",
	"negative_int",
	"orphan",
	"parent1.boolmap.notok3",
	"parent1.boolmap.ok1",
	"parent1.boolmap.ok2",
	"parent1.child1.empty",
	"parent1.child1.grandchild1.ids",
	"parent1.child1.grandchild1.on",
	"parent1.child1.name",
	"parent1.child1.type",
	"parent1.floatmap.key1",
	"parent1.floatmap.key2",
	"parent1.floatmap.key3",
	"parent1.id",
	"parent1.intmap.key1",
	"parent1.intmap.key2",
	"parent1.intmap.key3",
	"parent1.name",
	"parent1.strmap.key1",
	"parent1.strmap.key2",
	"parent1.strmap.key3",
	"parent1.strsmap.key1",
	"parent1.strsmap.key2",
	"parent2.child2.empty",
	"parent2.child2.grandchild2.ids",
	"parent2.child2.grandchild2.on",
	"parent2.child2.name",
	"parent2.id",
	"parent2.name",
	"strbool",
	"strbools",
	"time",
	"type",
}

var testKeyMap = map[string][]string{
	"bools":                          {"bools"},
	"duration":                       {"duration"},
	"empty":                          {"empty"},
	"intbools":                       {"intbools"},
	"negative_int":                   {"negative_int"},
	"orphan":                         {"orphan"},
	"parent1":                        {"parent1"},
	"parent1.boolmap":                {"parent1", "boolmap"},
	"parent1.boolmap.notok3":         {"parent1", "boolmap", "notok3"},
	"parent1.boolmap.ok1":            {"parent1", "boolmap", "ok1"},
	"parent1.boolmap.ok2":            {"parent1", "boolmap", "ok2"},
	"parent1.child1":                 {"parent1", "child1"},
	"parent1.child1.empty":           {"parent1", "child1", "empty"},
	"parent1.child1.grandchild1":     {"parent1", "child1", "grandchild1"},
	"parent1.child1.grandchild1.ids": {"parent1", "child1", "grandchild1", "ids"},
	"parent1.child1.grandchild1.on":  {"parent1", "child1", "grandchild1", "on"},
	"parent1.child1.name":            {"parent1", "child1", "name"},
	"parent1.child1.type":            {"parent1", "child1", "type"},
	"parent1.floatmap":               {"parent1", "floatmap"},
	"parent1.floatmap.key1":          {"parent1", "floatmap", "key1"},
	"parent1.floatmap.key2":          {"parent1", "floatmap", "key2"},
	"parent1.floatmap.key3":          {"parent1", "floatmap", "key3"},
	"parent1.id":                     {"parent1", "id"},
	"parent1.intmap":                 {"parent1", "intmap"},
	"parent1.intmap.key1":            {"parent1", "intmap", "key1"},
	"parent1.intmap.key2":            {"parent1", "intmap", "key2"},
	"parent1.intmap.key3":            {"parent1", "intmap", "key3"},
	"parent1.name":                   {"parent1", "name"},
	"parent1.strmap":                 {"parent1", "strmap"},
	"parent1.strmap.key1":            {"parent1", "strmap", "key1"},
	"parent1.strmap.key2":            {"parent1", "strmap", "key2"},
	"parent1.strmap.key3":            {"parent1", "strmap", "key3"},
	"parent1.strsmap":                {"parent1", "strsmap"},
	"parent1.strsmap.key1":           {"parent1", "strsmap", "key1"},
	"parent1.strsmap.key2":           {"parent1", "strsmap", "key2"},
	"parent2":                        {"parent2"},
	"parent2.child2":                 {"parent2", "child2"},
	"parent2.child2.empty":           {"parent2", "child2", "empty"},
	"parent2.child2.grandchild2":     {"parent2", "child2", "grandchild2"},
	"parent2.child2.grandchild2.ids": {"parent2", "child2", "grandchild2", "ids"},
	"parent2.child2.grandchild2.on":  {"parent2", "child2", "grandchild2", "on"},
	"parent2.child2.name":            {"parent2", "child2", "name"},
	"parent2.id":                     {"parent2", "id"},
	"parent2.name":                   {"parent2", "name"},
	"strbool":                        {"strbool"},
	"strbools":                       {"strbools"},
	"time":                           {"time"},
	"type":                           {"type"},
}

// `parent1.child1.type` and `type` are excluded as their
// values vary between files.
var testAll = `bools -> [true false true]
duration -> 3s
empty -> map[]
intbools -> [1 0 1]
negative_int -> -1234
orphan -> [red blue orange]
parent1.boolmap.notok3 -> false
parent1.boolmap.ok1 -> true
parent1.boolmap.ok2 -> true
parent1.child1.empty -> map[]
parent1.child1.grandchild1.ids -> [1 2 3]
parent1.child1.grandchild1.on -> true
parent1.child1.name -> child1
parent1.floatmap.key1 -> 1.1
parent1.floatmap.key2 -> 1.2
parent1.floatmap.key3 -> 1.3
parent1.id -> 1234
parent1.intmap.key1 -> 1
parent1.intmap.key2 -> 1
parent1.intmap.key3 -> 1
parent1.name -> parent1
parent1.strmap.key1 -> val1
parent1.strmap.key2 -> val2
parent1.strmap.key3 -> val3
parent1.strsmap.key1 -> [val1 val2 val3]
parent1.strsmap.key2 -> [val4 val5]
parent2.child2.empty -> map[]
parent2.child2.grandchild2.ids -> [4 5 6]
parent2.child2.grandchild2.on -> true
parent2.child2.name -> child2
parent2.id -> 5678
parent2.name -> parent2
strbool -> 1
strbools -> [1 t f]
time -> 2019-01-01`

var testParent2 = `child2.empty -> map[]
child2.grandchild2.ids -> [4 5 6]
child2.grandchild2.on -> true
child2.name -> child2
id -> 5678
name -> parent2`

type Case struct {
	koanf    *koanf.Koanf
	file     string
	parser   koanf.Parser
	typeName string
}

// 'Flat' Case instances to be used in multiple tests. These will not be
// mutated.
var flatCases = []Case{
	{koanf: koanf.New(delim), file: mockDotEnv, parser: dotenv.Parser(), typeName: "dotenv"},
}

// Case instances to be used in multiple tests. These will not be mutated.
var cases = []Case{
	{koanf: koanf.New(delim), file: mockJSON, parser: json.Parser(), typeName: "json"},
	{koanf: koanf.New(delim), file: mockYAML, parser: yaml.Parser(), typeName: "yml"},
	{koanf: koanf.New(delim), file: mockTOML, parser: toml.Parser(), typeName: "toml"},
	{koanf: koanf.New(delim), file: mockHCL, parser: hcl.Parser(true), typeName: "hcl"},
	{koanf: koanf.New(delim), file: mockHJSON, parser: hjson.Parser(), typeName: "hjson"},
}

func init() {
	// Preload 4 Koanf instances with their providers and config.
	if err := cases[0].koanf.Load(file.Provider(cases[0].file), json.Parser()); err != nil {
		log.Fatalf("error loading config file: %v", err)
	}
	if err := cases[1].koanf.Load(file.Provider(cases[1].file), yaml.Parser()); err != nil {
		log.Fatalf("error loading config file: %v", err)
	}
	if err := cases[2].koanf.Load(file.Provider(cases[2].file), toml.Parser()); err != nil {
		log.Fatalf("error loading config file: %v", err)
	}
	if err := cases[3].koanf.Load(file.Provider(cases[3].file), hcl.Parser(true)); err != nil {
		log.Fatalf("error loading config file: %v", err)
	}
	if err := cases[4].koanf.Load(file.Provider(cases[4].file), hjson.Parser()); err != nil {
		log.Fatalf("error loading config file: %v", err)
	}

	// Preload 1 'flat' Koanf instances with their providers and config.
	if err := flatCases[0].koanf.Load(file.Provider(flatCases[0].file), dotenv.Parser()); err != nil {
		log.Fatalf("error loading config file: %v", err)
	}
}

func BenchmarkLoadFile(b *testing.B) {
	k := koanf.New(delim)

	// Don't use TOML here because it distorts memory benchmarks due to high memory use
	providers := []*file.File{file.Provider(mockJSON), file.Provider(mockYAML)}
	parsers := []koanf.Parser{json.Parser(), yaml.Parser()}

	b.ResetTimer()
	for n := 0; n < b.N; n++ {
		if err := k.Load(providers[n%2], parsers[n%2]); err != nil {
			b.Fatalf("Unexpected error: %+v", k)
		}
	}
}

func TestLoadFile(t *testing.T) {
	// Load a non-existent file.
	_, err := file.Provider("does-not-exist").ReadBytes()
	assert.NotNil(t, err, "no error for non-existent file")

	// Load a valid file.
	_, err = file.Provider(mockJSON).ReadBytes()
	assert.Nil(t, err, "error loading file")
}

func TestLoadFlatFileAllKeys(t *testing.T) {
	assert := assert.New(t)
	re, _ := regexp.Compile("(.+?)?type \\-> (.*)\n")
	for _, c := range flatCases {
		// Check against testKeys.
		assert.Equal(flatTestKeys, c.koanf.Keys(), fmt.Sprintf("loaded keys mismatch: %v", c.typeName))

		// Check against keyMap.
		assert.EqualValues(flatTestKeyMap, c.koanf.KeyMap(), "keymap doesn't match")

		// Replace the "type" fields that varies across different files
		// to do a complete key -> value map match with testAll.
		s := strings.TrimSpace(re.ReplaceAllString(c.koanf.Sprint(), ""))
		assert.Equal(flatTestAll, s, fmt.Sprintf("key -> value list mismatch: %v", c.typeName))
	}
}

func TestLoadFileAllKeys(t *testing.T) {
	assert := assert.New(t)
	re, _ := regexp.Compile("(.+?)?type \\-> (.*)\n")
	for _, c := range cases {
		// Check against testKeys.
		assert.Equal(testKeys, c.koanf.Keys(), fmt.Sprintf("loaded keys mismatch: %v", c.typeName))

		// Check against keyMap.
		assert.EqualValues(testKeyMap, c.koanf.KeyMap(), "keymap doesn't match")

		// Replace the "type" fields that varies across different files
		// to do a complete key -> value map match with testAll.
		s := strings.TrimSpace(re.ReplaceAllString(c.koanf.Sprint(), ""))
		assert.Equal(testAll, s, fmt.Sprintf("key -> value list mismatch: %v", c.typeName))
	}
}

func TestDelim(t *testing.T) {
	k1 := koanf.New(".")
	assert.Equal(t, k1.Delim(), ".")

	k2 := koanf.New("/")
	assert.Equal(t, k2.Delim(), "/")
}

func TestLoadMergeYamlJson(t *testing.T) {
	var (
		assert = assert.New(t)
		k      = koanf.New(delim)
	)

	assert.NoError(k.Load(file.Provider(mockYAML), yaml.Parser()),
		"error loading file")
	// loading json after yaml causes the intbools to be loaded as []float64
	assert.NoError(k.Load(file.Provider(mockJSON), yaml.Parser()),
		"error loading file")

	// checking that there is no issues with expecting it to be an []int64
	v := k.Int64s("intbools")
	assert.Len(v, 3)

	defer func() {
		if err := recover(); err != nil {
			assert.Failf("panic", "received panic: %v", err)
		}
	}()

	v2 := k.MustInt64s("intbools")
	assert.Len(v2, 3)
}

func TestLoadMergeJsonYaml(t *testing.T) {
	var (
		assert = assert.New(t)
		k      = koanf.New(delim)
	)

	assert.NoError(k.Load(file.Provider(mockJSON), yaml.Parser()),
		"error loading file")
	// loading yaml after json causes the intbools to be loaded as []int after json loaded it with []float64
	assert.NoError(k.Load(file.Provider(mockYAML), yaml.Parser()),
		"error loading file")

	// checking that there is no issues with expecting it to be an []float64
	v := k.Float64s("intbools")
	assert.Len(v, 3)

	defer func() {
		if err := recover(); err != nil {
			assert.Failf("panic", "received panic: %v", err)
		}
	}()

	v2 := k.MustFloat64s("intbools")
	assert.Len(v2, 3)
}

func TestLoadMerge(t *testing.T) {
	var (
		assert = assert.New(t)
		// Load several types into a fresh Koanf instance.
		k = koanf.New(delim)
	)
	for _, c := range cases {
		assert.Nil(k.Load(file.Provider(c.file), c.parser),
			fmt.Sprintf("error loading: %v", c.file))

		// Check against testKeys.
		assert.Equal(testKeys, k.Keys(), fmt.Sprintf("loaded keys don't match in: %v", c.file))

		// The 'type' fields in different file types have different values.
		// As each subsequent file is loaded, the previous value should be overridden.
		assert.Equal(c.typeName, k.String("type"), "types don't match")
		assert.Equal(c.typeName, k.String("parent1.child1.type"), "types don't match")
	}

	// Load env provider and override value.
	t.Setenv("PREFIX_PARENT1.CHILD1.TYPE", "env")

	err := k.Load(env.Provider(".", env.Opt{
		Prefix: "PREFIX_",
		TransformFunc: func(k, v string) (string, any) {
			return strings.ReplaceAll(strings.ToLower(k), "prefix_", ""), v
		},
	}), nil)

	assert.Nil(err, "error loading env")
	assert.Equal("env", k.String("parent1.child1.type"), "types don't match")

	// Test the env provider than can mutate the value to upper case
	err = k.Load(env.Provider(".", env.Opt{
		Prefix: "PREFIX_",
		TransformFunc: func(k string, v string) (string, any) {
			return strings.ReplaceAll(strings.ToLower(k), "prefix_", ""), strings.ToUpper(v)
		},
	}), nil)

	assert.Nil(err, "error loading env with value")
	assert.Equal("ENV", k.String("parent1.child1.type"), "types don't match")

	// Override with the confmap provider.
	k.Load(confmap.Provider(map[string]any{
		"parent1.child1.type": "confmap",
		"type":                "confmap",
	}, "."), nil)
	assert.Equal("confmap", k.String("parent1.child1.type"), "types don't match")
	assert.Equal("confmap", k.String("type"), "types don't match")

	// Override with the rawbytes provider.
	assert.Nil(k.Load(rawbytes.Provider([]byte(`{"type": "rawbytes", "parent1": {"child1": {"type": "rawbytes"}}}`)), json.Parser()),
		"error loading raw bytes")
	assert.Equal("rawbytes", k.String("parent1.child1.type"), "types don't match")
	assert.Equal("rawbytes", k.String("type"), "types don't match")
}

func TestFlags(t *testing.T) {
	var (
		assert = assert.New(t)
		def    = koanf.New(delim)
	)
	assert.Nil(def.Load(file.Provider(mockJSON), json.Parser()), "error loading file")

	// Override with the posflag provider.
	f := pflag.NewFlagSet("test", pflag.ContinueOnError)

	// Key that exists in the loaded conf. Should overwrite with Set().
	f.String("parent1.child1.type", "flag", "")
	f.Set("parent1.child1.type", "flag")
	f.StringSlice("stringslice", []string{"a", "b", "c"}, "")
	f.IntSlice("intslice", []int{1, 2, 3}, "")

	// Key that doesn't exist in the loaded file conf. Should merge the default value.
	f.String("flagkey", "flag", "")

	// Key that exists in the loaded conf but no Set(). Default value shouldn't be merged.
	f.String("parent1.name", "flag", "")

	// Initialize the provider with the Koanf instance passed where default values
	// will merge if the keys are not present in the conf map.
	{
		k := def.Copy()
		assert.Nil(k.Load(posflag.Provider(f, ".", k), nil), "error loading posflag")
		assert.Equal("flag", k.String("parent1.child1.type"), "types don't match")
		assert.Equal("flag", k.String("flagkey"), "value doesn't match")
		assert.NotEqual("flag", k.String("parent1.name"), "value doesn't match")
		assert.Equal([]string{"a", "b", "c"}, k.Strings("stringslice"), "value doesn't match")
		assert.Equal([]int{1, 2, 3}, k.Ints("intslice"), "value doesn't match")
	}

	// Test the posflag provider can mutate the value to upper case
	{
		k := def.Copy()
		assert.Nil(k.Load(posflag.ProviderWithValue(f, ".", nil, func(k string, v string) (string, any) {
			return strings.Replace(strings.ToLower(k), "prefix_", "", -1), strings.ToUpper(v)
		}), nil), "error loading posflag")
		assert.Equal("FLAG", k.String("parent1.child1.type"), "types don't match")
	}

	// Test without passing the Koanf instance where default values will not merge.
	{
		k := def.Copy()
		assert.Nil(k.Load(posflag.Provider(f, ".", nil), nil), "error loading posflag")
		assert.Equal("flag", k.String("parent1.child1.type"), "types don't match")
		assert.Equal("", k.String("flagkey"), "value doesn't match")
		assert.NotEqual("", k.String("parent1.name"), "value doesn't match")
	}

	// Override with the basicflag provider.
	{
		k := def.Copy()
		bf := flag.NewFlagSet("test", flag.ContinueOnError)
		bf.String("parent1.child1.type", "flag", "")
		bf.String("parent2.child2.name", "override-default", "")
		bf.Set("parent1.child1.type", "basicflag")
		assert.Nil(k.Load(basicflag.Provider(bf, "."), nil), "error loading basicflag")
		assert.Equal("basicflag", k.String("parent1.child1.type"), "types don't match")
		assert.Equal("override-default", k.String("parent2.child2.name"), "basicflag default value override failed")
	}

	// No default-value override behaviour.
	{
		k := def.Copy()
		bf := flag.NewFlagSet("test", flag.ContinueOnError)
		bf.String("parent1.child1.name", "override-default", "")
		bf.String("parent2.child2.name", "override-default", "")
		bf.Set("parent2.child2.name", "custom")
		assert.Nil(k.Load(basicflag.Provider(bf, ".", &basicflag.Opt{KeyMap: def}), nil), "error loading basicflag")
		assert.Equal("child1", k.String("parent1.child1.name"), "basicflag default overwrote")
		assert.Equal("custom", k.String("parent2.child2.name"), "basicflag set failed")
	}

	// Override with the basicflag provider.
	{
		k := def.Copy()
		bf := flag.NewFlagSet("test", flag.ContinueOnError)
		bf.String("parent1.child1.type", "flag", "")
		bf.String("parent2.child2.name", "override-default", "")
		bf.Set("parent1.child1.type", "basicflag")
		assert.Nil(k.Load(basicflag.ProviderWithValue(bf, ".", nil), nil), "error loading basicflag")
		assert.Equal("basicflag", k.String("parent1.child1.type"), "types don't match")
		assert.Equal("override-default", k.String("parent2.child2.name"), "basicflag default value override failed")
	}

	// No default-value override behaviour.
	{
		k := def.Copy()
		bf := flag.NewFlagSet("test", flag.ContinueOnError)
		bf.String("parent1.child1.name", "override-default", "")
		bf.String("parent2.child2.name", "override-default", "")
		bf.Set("parent2.child2.name", "custom")
		assert.Nil(k.Load(basicflag.ProviderWithValue(bf, ".", nil, def), nil), "error loading basicflag")
		assert.Equal("child1", k.String("parent1.child1.name"), "basicflag default overwrote")
		assert.Equal("custom", k.String("parent2.child2.name"), "basicflag set failed")
	}

	// Override with the basicflag provider.
	{
		k := def.Copy()
		bf := flag.NewFlagSet("test", flag.ContinueOnError)
		bf.String("parent1.child1.type", "flag", "")
		bf.Set("parent1.child1.type", "basicflag")
		assert.Nil(k.Load(basicflag.Provider(bf, "."), nil), "error loading basicflag")
		assert.Equal("basicflag", k.String("parent1.child1.type"), "types don't match")
	}

	// Test the basicflag provider can mutate the value to upper case
	{
		k := def.Copy()
		bf := flag.NewFlagSet("test", flag.ContinueOnError)
		bf.String("parent1.child1.type", "flag", "")
		bf.Set("parent1.child1.type", "basicflag")
		assert.Nil(k.Load(basicflag.ProviderWithValue(bf, ".", func(k string, v string) (string, any) {
			return strings.Replace(strings.ToLower(k), "prefix_", "", -1), strings.ToUpper(v)
		}), nil), "error loading basicflag")
		assert.Equal("BASICFLAG", k.String("parent1.child1.type"), "types don't match")
	}
}

func TestBasicFlagTransformedKeys(t *testing.T) {
	k := koanf.New(delim)
	require.NoError(t, k.Set("db.port", "80"))
	require.NoError(t, k.Set("db.host", "from-file"))

	fs := flag.NewFlagSet("test", flag.ContinueOnError)
	fs.String("port", "", "")
	fs.String("name", "", "")
	fs.String("fallback", "db.host=localhost", "")
	fs.String("other", "db.name=default", "")
	require.NoError(t, fs.Parse([]string{"--port=db.port=8080", "--name=db.name=explicit"}))

	var calls int
	p := basicflag.ProviderWithValue(fs, delim, func(_, value string) (string, any) {
		calls++
		key, val, _ := strings.Cut(value, "=")
		return key, val
	}, k)
	require.NoError(t, k.Load(p, nil))
	assert.Equal(t, 4, calls)
	assert.Equal(t, "8080", k.String("db.port"))
	assert.Equal(t, "from-file", k.String("db.host"))
	assert.Equal(t, "explicit", k.String("db.name"))
}

func TestConfMapValues(t *testing.T) {
	var (
		assert = assert.New(t)
		k      = koanf.New(delim)
	)
	assert.Nil(k.Load(file.Provider(mockJSON), json.Parser()), "error loading file")
	var (
		c1  = k.All()
		ra1 = k.Raw()
		r1  = k.Cut("parent2").Raw()
	)

	k = koanf.New(delim)
	assert.Nil(k.Load(file.Provider(mockJSON), json.Parser()), "error loading file")
	var (
		c2  = k.All()
		ra2 = k.Raw()
		r2  = k.Cut("parent2").Raw()
	)

	assert.EqualValues(c1, c2, "conf map mismatch")
	assert.EqualValues(ra1, ra2, "conf map mismatch")
	assert.EqualValues(r1, r2, "conf map mismatch")
}

func TestCutCopy(t *testing.T) {
	// Instance 1.
	var (
		assert = assert.New(t)
		k1     = koanf.New(delim)
	)
	assert.Nil(k1.Load(file.Provider(mockJSON), json.Parser()),
		"error loading file")
	var (
		cp1   = k1.Copy()
		cut1  = k1.Cut("")
		cutp1 = k1.Cut("parent2")
	)

	// Instance 2.
	k2 := koanf.New(delim)
	assert.Nil(k2.Load(file.Provider(mockJSON), json.Parser()),
		"error loading file")
	var (
		cp2   = k2.Copy()
		cut2  = k2.Cut("")
		cutp2 = k2.Cut("parent2")
	)

	assert.EqualValues(cp1.All(), cp2.All(), "conf map mismatch")
	assert.EqualValues(cut1.All(), cut2.All(), "conf map mismatch")
	assert.EqualValues(cutp1.All(), cutp2.All(), "conf map mismatch")
	assert.Equal(testParent2, strings.TrimSpace(cutp1.Sprint()), "conf map mismatch")
	assert.Equal(strings.TrimSpace(cutp1.Sprint()), strings.TrimSpace(cutp2.Sprint()), "conf map mismatch")

	// Cut a single field with no children. Should return empty conf maps.
	assert.Equal(k1.Cut("type").Keys(), k2.Cut("type").Keys(), "single field cut mismatch")
	assert.Equal(k1.Cut("xxxx").Keys(), k2.Cut("xxxx").Keys(), "single field cut mismatch")
	assert.Equal(len(k1.Cut("type").Raw()), 0, "non-map cut returned items")
}

func TestWithMergeFunc(t *testing.T) {
	var (
		assert = assert.New(t)
		k      = koanf.New(delim)
	)

	assert.NoError(k.Load(rawbytes.Provider([]byte(`{"foo":"bar"}`)), json.Parser()))
	assert.NoError(k.Load(rawbytes.Provider([]byte(`{"baz":"bar"}`)), json.Parser(), koanf.WithMergeFunc(func(a, b map[string]any) error {
		// No merge
		return nil
	})))

	assert.Equal(map[string]any{
		"foo": "bar",
	}, k.All(), "expects the result of the first load only")

	err := errors.New("stub")
	assert.ErrorIs(k.Load(rawbytes.Provider([]byte(`{"baz":"bar"}`)), json.Parser(), koanf.WithMergeFunc(func(a, b map[string]any) error {
		return err
	})), err, "expects the error thrown by WithMergeFunc")
}

func TestWithMergeFuncGetNoDeadlock(t *testing.T) {
	k := koanf.New(delim)

	require.NoError(t, k.Load(rawbytes.Provider([]byte(`{"key":"old"}`)), json.Parser()))

	done := make(chan struct{})
	go func() {
		defer close(done)
		err := k.Load(rawbytes.Provider([]byte(`{"key":"new"}`)), json.Parser(), koanf.WithMergeFunc(func(src, dest map[string]any) error {
			// Calling a typed getter inside the merge func must not deadlock.
			_ = k.String("key")
			maps.Copy(dest, src)
			return nil
		}))
		require.NoError(t, err)
	}()

	select {
	case <-done:
	case <-time.After(5 * time.Second):
		t.Fatal("deadlock: merge func calling GetString blocked for 5s")
	}

	assert.New(t).Equal("new", k.String("key"))
}

func TestMerge(t *testing.T) {
	var (
		assert = assert.New(t)
		k      = koanf.New(delim)
	)
	assert.Nil(k.Load(file.Provider(mockJSON), json.Parser()),
		"error loading file")

	// Make two different cuts that'll have different confmaps.
	var (
		cut1 = k.Cut("parent1")
		cut2 = k.Cut("parent2")
	)
	assert.NotEqual(cut1.All(), cut2.All(), "different cuts incorrectly match")
	assert.NotEqual(cut1.Sprint(), cut2.Sprint(), "different cuts incorrectly match")

	// Create an empty Koanf instance.
	k2 := koanf.New(delim)

	// Merge cut1 into it and check if they match.
	k2.Merge(cut1)
	assert.Equal(cut1.All(), k2.All(), "conf map mismatch")
}

func TestRaw_YamlTypes(t *testing.T) {
	var (
		assert = assert.New(t)
		k      = koanf.New(delim)
	)

	assert.Nil(k.Load(file.Provider(mockYAML), yaml.Parser()),
		"error loading file")
	raw := k.Raw()

	i, ok := raw["intbools"]
	assert.True(ok, "ints key does not exist in the map")

	arr, ok := i.([]any)
	assert.True(ok, "arr slice is not array of integers")

	for _, integer := range arr {
		if _, ok := integer.(int); !ok {
			assert.Failf("failure", "%v not an integer but %T", integer, integer)
		}
	}
}

func TestRaw_JsonTypes(t *testing.T) {
	var (
		assert = assert.New(t)
		k      = koanf.New(delim)
	)

	assert.Nil(k.Load(file.Provider(mockJSON), json.Parser()),
		"error loading file")
	raw := k.Raw()

	i, ok := raw["intbools"]
	assert.True(ok, "ints key does not exist in the map")

	arr, ok := i.([]any)
	assert.True(ok, "arr slice is not array of integers")

	for _, integer := range arr {
		if _, ok := integer.(float64); !ok {
			assert.Failf("failure", "%v not an integer but %T", integer, integer)
		}
	}
}

func TestMergePreservesSource(t *testing.T) {
	defaults := confmap.Provider(map[string]any{"server.port": 80}, delim)
	k := koanf.New(delim)
	require.NoError(t, k.Load(defaults, nil))
	require.NoError(t, k.Set("server.port", 8080))

	other := koanf.New(delim)
	require.NoError(t, other.Load(defaults, nil))
	assert.Equal(t, 80, other.Int("server.port"))

	rows := []map[string]any{{"labels": []any{map[any]any{1: "one"}}}, nil}
	src := map[string]any{"rows": rows, "empty": map[string]any(nil)}
	require.NoError(t, k.Set("app", src))
	require.NoError(t, k.Set("app.debug", true))
	assert.Equal(t, []map[string]any{{"labels": []any{map[string]any{"1": "one"}}}, nil}, k.Get("app.rows"))
	assert.Equal(t, map[string]any(nil), k.Get("app.empty"))
	assert.Equal(t, []any{map[any]any{1: "one"}}, rows[0]["labels"])
	assert.NotContains(t, src, "debug")
}

func TestMergeNilNestedMap(t *testing.T) {
	for _, strict := range []bool{false, true} {
		t.Run(fmt.Sprintf("strict=%v", strict), func(t *testing.T) {
			k := koanf.NewWithConf(koanf.Conf{Delim: delim, StrictMerge: strict})
			require.NoError(t, k.Set("parent", map[string]any(nil)))
			require.NoError(t, k.Set("other", "preserved"))
			require.NoError(t, k.Set("parent.child", "value"))
			require.Equal(t, "value", k.Get("parent.child"))
			require.Equal(t, "preserved", k.Get("other"))
		})
	}
}

func TestMergeStrictError(t *testing.T) {
	assert := assert.New(t)

	ks := koanf.NewWithConf(koanf.Conf{
		Delim:       delim,
		StrictMerge: true,
	})

	assert.Nil(ks.Load(confmap.Provider(map[string]any{
		"parent2": map[string]any{
			"child2": map[string]any{
				"grandchild2": map[string]any{
					"ids": 123,
				},
			},
		},
	}, delim), nil))

	err := ks.Load(file.Provider(mockYAML), yaml.Parser())
	assert.Error(err)
	assert.True(strings.HasPrefix(err.Error(), "incorrect types at key parent2.child2.grandchild2"))
}

func TestMergeAt(t *testing.T) {
	var (
		assert = assert.New(t)
		k      = koanf.New(delim)
	)
	assert.Nil(k.Load(file.Provider(mockYAML), yaml.Parser()),
		"error loading file")

	// Get expected koanf, and root data
	var (
		expected = k.Cut("parent2")
		rootData = map[string]any{
			"name": k.String("parent2.name"),
			"id":   k.Int("parent2.id"),
		}
	)

	// Get nested test data to merge at path
	child2 := koanf.New(delim)
	assert.Nil(child2.Load(confmap.Provider(map[string]any{
		"name":  k.String("parent2.child2.name"),
		"empty": k.Get("parent2.child2.empty"),
	}, delim), nil))
	grandChild := k.Cut("parent2.child2.grandchild2")

	// Create test koanf
	ordered := koanf.New(delim)
	assert.Nil(ordered.Load(confmap.Provider(rootData, delim), nil))

	// Merge at path in order, first child2, then child2.grandchild2
	ordered.MergeAt(child2, "child2")
	ordered.MergeAt(grandChild, "child2.grandchild2")
	assert.Equal(expected.Get(""), ordered.Get(""), "conf map mismatch")

	// Create test koanf
	reversed := koanf.New(delim)
	assert.Nil(reversed.Load(confmap.Provider(rootData, delim), nil))

	// Merge at path in reverse order, first child2.grandchild2, then child2
	reversed.MergeAt(grandChild, "child2.grandchild2")
	reversed.MergeAt(child2, "child2")
	assert.Equal(expected.Get(""), reversed.Get(""), "conf map mismatch")
}

func TestSet(t *testing.T) {
	var (
		assert = assert.New(t)
		k      = koanf.New(delim)
	)
	assert.Nil(k.Load(file.Provider(mockYAML), yaml.Parser()),
		"error loading file")

	assert.Nil(k.Set("parent1.name", "new"))
	assert.Equal(k.String("parent1.name"), "new")

	assert.Nil(k.Set("parent1.child1.name", 123))
	assert.Equal(k.Int("parent1.child1.name"), 123)

	assert.Nil(k.Set("parent1.child1.grandchild1.ids", []int{5}))
	assert.Equal(k.Ints("parent1.child1.grandchild1.ids"), []int{5})

	assert.Nil(k.Set("parent1.child1.grandchild1", 123))
	assert.Equal(k.Int("parent1.child1.grandchild1"), 123)
	assert.Equal(k.Int("parent1.child1.grandchild1.ids"), 0)

	assert.Nil(k.Set("parent1.child1.grandchild1", map[string]any{"name": "new"}))
	assert.Equal(k.Get("parent1.child1.grandchild1"), map[string]any{"name": "new"})
}

func TestMarshal(t *testing.T) {
	assert := assert.New(t)

	for _, c := range cases {
		// HCL does not support marshalling.
		if c.typeName == "hcl" {
			continue
		}

		// Load config.
		k := koanf.New(delim)
		assert.NoError(k.Load(file.Provider(c.file), c.parser),
			fmt.Sprintf("error loading: %v", c.file))

		// Serialize / marshal into raw bytes using the parser.
		b, err := k.Marshal(c.parser)
		assert.NoError(err, "error marshalling")

		// Reload raw serialize bytes into a new koanf instance.
		k = koanf.New(delim)
		assert.NoError(k.Load(rawbytes.Provider(b), c.parser),
			fmt.Sprintf("error loading: %v", c.file))

		// Check if values are intact.
		assert.Equal(float64(1234), c.koanf.MustFloat64("parent1.id"))
		assert.Equal([]string{"red", "blue", "orange"}, c.koanf.MustStrings("orphan"))
		assert.Equal([]int64{1, 2, 3}, c.koanf.MustInt64s("parent1.child1.grandchild1.ids"))
	}
}

func TestGetExists(t *testing.T) {
	assert := assert.New(t)

	type exCase struct {
		path   string
		exists bool
	}
	exCases := []exCase{
		{"xxxxx", false},
		{"parent1.child2", false},
		{"child1", false},
		{"child2", false},
		{"type", true},
		{"parent1", true},
		{"parent2", true},
		{"parent1.name", true},
		{"parent2.name", true},
		{"parent1.child1", true},
		{"parent2.child2", true},
		{"parent1.child1.grandchild1", true},
		{"parent1.child1.grandchild1.on", true},
		{"parent2.child2.grandchild2.on", true},
	}
	for _, c := range exCases {
		assert.Equal(c.exists, cases[0].koanf.Exists(c.path),
			fmt.Sprintf("path resolution failed: %s", c.path))
		assert.Equal(c.exists, cases[0].koanf.Get(c.path) != nil,
			fmt.Sprintf("path resolution failed: %s", c.path))
	}
}

func TestSlices(t *testing.T) {
	assert := assert.New(t)

	// Load a slice of confmaps [{}, {}].
	var mp map[string]any
	err := encjson.Unmarshal([]byte(`{
		"parent": [
			{"value": 1, "sub": {"value": "1"}},
			{"value": 2, "sub": {"value": "2"}}
		],
		"another": "123"
	}`), &mp)
	assert.NoError(err, "error marshalling test payload")
	k := koanf.New(delim)
	assert.NoError(k.Load(confmap.Provider(mp, "."), nil))

	assert.Empty(k.Slices("x"))
	assert.Empty(k.Slices("parent.value"))
	assert.Empty(k.Slices("parent.value.sub"))

	slices := k.Slices("parent")
	assert.NotNil(slices, "got nil slice of confmap")
	assert.NotEmpty(slices, "got empty confmap slice")

	for i, s := range slices {
		assert.Equal(s.Int("value"), i+1)
		assert.Equal(s.String("sub.value"), fmt.Sprintf("%d", i+1))
	}
}

func TestSlicesNativeMapSlice(t *testing.T) {
	assert := assert.New(t)

	// A natively-typed []map[string]any (as produced by the confmap and
	// structs providers, and named in Slices' own doc) must be handled too,
	// not just a []any of maps decoded by a parser. It was silently dropped.
	k := koanf.New(delim)
	require.NoError(t, k.Load(confmap.Provider(map[string]any{
		"servers": []map[string]any{
			{"host": "a", "port": 1},
			{"host": "b", "port": 2},
		},
	}, "."), nil))

	slices := k.Slices("servers")
	require.Len(t, slices, 2, "Slices dropped a []map[string]any value")
	assert.Equal("a", slices[0].String("host"))
	assert.Equal(1, slices[0].Int("port"))
	assert.Equal("b", slices[1].String("host"))
	assert.Equal(2, slices[1].Int("port"))
}

func TestSlicesEdgeCases(t *testing.T) {
	for _, tt := range []struct {
		name  string
		value any
		want  []map[string]any
	}{
		{"nil_native_slice", []map[string]any(nil), []map[string]any{}},
		{"empty_native_slice", []map[string]any{}, []map[string]any{}},
		{"nil_interface_slice", []any(nil), []map[string]any{}},
		{"empty_interface_slice", []any{}, []map[string]any{}},
		{"nil_and_empty_native_maps", []map[string]any{nil, {}}, []map[string]any{{}, {}}},
		{"nil_and_empty_interface_maps", []any{map[string]any(nil), map[string]any{}}, []map[string]any{{}, {}}},
		{
			"mixed_interface_slice",
			[]any{nil, 42, map[string]any{"host": "a"}, "invalid", map[string]any{"host": "b"}},
			[]map[string]any{{"host": "a"}, {"host": "b"}},
		},
	} {
		t.Run(tt.name, func(t *testing.T) {
			k := koanf.New(delim)
			require.NoError(t, k.Load(confmap.Provider(map[string]any{"servers": tt.value}, ""), nil))

			slices := k.Slices("servers")
			require.NotNil(t, slices)
			require.Len(t, slices, len(tt.want))
			for i, child := range slices {
				assert.Equal(t, tt.want[i], child.Raw())
			}
		})
	}
}

func TestSlicesCopyIsolation(t *testing.T) {
	for _, native := range []bool{false, true} {
		name := "interface_slice"
		if native {
			name = "native_slice"
		}
		t.Run(name, func(t *testing.T) {
			// Reuse the same map to check that siblings are independent too.
			mp := map[string]any{"nested": map[string]any{"host": "original"}}
			var value any = []any{mp, mp}
			if native {
				value = []map[string]any{mp, mp}
			}

			k := koanf.New("/")
			require.NoError(t, k.Load(confmap.Provider(map[string]any{"servers": value}, ""), nil))
			before := k.Get("servers")
			slices := k.Slices("servers")
			require.Len(t, slices, 2)
			assert.Equal(t, "/", slices[0].Delim())
			assert.Equal(t, "original", slices[0].String("nested/host"))

			require.NoError(t, slices[0].Set("nested/host", "changed"))
			assert.Equal(t, "changed", slices[0].String("nested/host"))
			assert.Equal(t, "original", slices[1].String("nested/host"))
			assert.Equal(t, before, k.Get("servers"))
		})
	}
}

func TestGetSliceCopy(t *testing.T) {
	k := koanf.New(delim)
	for _, v := range [][]any{nil, {}} {
		require.NoError(t, k.Set("items", v))
		assert.Equal(t, v, k.Get("items"))
	}

	require.NoError(t, k.Set("items", []any{1, "two", true, nil}))
	k.Get("items").([]any)[0] = 42
	assert.Equal(t, []any{1, "two", true, nil}, k.Get("items"))

	require.NoError(t, k.Set("items", []any{1, []byte("abc")}))
	k.Get("items").([]any)[1].([]byte)[0] = 'x'
	assert.Equal(t, []any{1, []byte("abc")}, k.Get("items"))
}

func BenchmarkGetScalarSlice(b *testing.B) {
	k := koanf.New(delim)
	require.NoError(b, k.Set("items", []any{1, 2, 3}))

	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		k.Get("items")
	}
}

func TestGetTypes(t *testing.T) {
	assert := assert.New(t)
	for _, c := range cases {
		assert.Equal(nil, c.koanf.Get("xxx"))
		assert.Equal(make(map[string]any), c.koanf.Get("empty"))

		// String and bytes.
		assert.Equal([]byte{}, c.koanf.Bytes("xxxx"))
		assert.Equal([]byte("parent1"), c.koanf.Bytes("parent1.name"))

		assert.Equal("", c.koanf.String("xxxx"))
		assert.Equal("parent1", c.koanf.String("parent1.name"))

		assert.Equal([]string{}, c.koanf.Strings("xxxx"))
		assert.Equal([]string{"red", "blue", "orange"}, c.koanf.Strings("orphan"))

		assert.Equal(map[string]string{"key1": "val1", "key2": "val2", "key3": "val3"}, c.koanf.StringMap("parent1.strmap"))
		assert.Equal(map[string][]string{"key1": {"val1", "val2", "val3"}, "key2": {"val4", "val5"}}, c.koanf.StringsMap("parent1.strsmap"))
		assert.Equal(map[string]string{}, c.koanf.StringMap("xxxx"))
		assert.Equal(map[string]string{}, c.koanf.StringMap("parent1.intmap"))

		// Bools.
		assert.Equal(false, c.koanf.Bool("xxxx"))
		assert.Equal(false, c.koanf.Bool("type"))
		assert.Equal(true, c.koanf.Bool("parent1.child1.grandchild1.on"))
		assert.Equal(true, c.koanf.Bool("strbool"))

		assert.Equal([]bool{}, c.koanf.Bools("xxxx"))
		assert.Equal([]bool{true, false, true}, c.koanf.Bools("bools"))
		assert.Equal([]bool{true, false, true}, c.koanf.Bools("intbools"))
		assert.Equal([]bool{true, true, false}, c.koanf.Bools("strbools"))

		assert.Equal(map[string]bool{"ok1": true, "ok2": true, "notok3": false}, c.koanf.BoolMap("parent1.boolmap"))
		assert.Equal(map[string]bool{"key1": true, "key2": true, "key3": true}, c.koanf.BoolMap("parent1.intmap"))
		assert.Equal(map[string]bool{}, c.koanf.BoolMap("xxxx"))

		// Others.
		assert.Equal(time.Duration(1234), c.koanf.Duration("parent1.id"))
		assert.Equal(time.Duration(0), c.koanf.Duration("xxxx"))
		assert.Equal(time.Second*3, c.koanf.Duration("duration"))

		assert.Equal(time.Time{}, c.koanf.Time("xxxx", "2006-01-02"))
		assert.Equal(time.Date(2019, 1, 1, 0, 0, 0, 0, time.UTC), c.koanf.Time("time", "2006-01-02"))

		assert.Equal([]string{}, c.koanf.MapKeys("xxxx"), "map keys mismatch")
		assert.Equal([]string{"bools", "duration", "empty", "intbools", "negative_int", "orphan", "parent1", "parent2", "strbool", "strbools", "time", "type"},
			c.koanf.MapKeys(""), "map keys mismatch")
		assert.Equal([]string{"key1", "key2", "key3"}, c.koanf.MapKeys("parent1.strmap"), "map keys mismatch")

		// Attempt to parse int=1234 as a Unix timestamp.
		assert.Equal(time.Date(1970, 1, 1, 0, 20, 34, 0, time.UTC), c.koanf.Time("parent1.id", "").UTC())
	}
}

func TestTimeUnixEpoch(t *testing.T) {
	for name, value := range map[string]any{
		"int": 0, "int64": int64(0), "float64": float64(0), "string": "0",
	} {
		t.Run(name, func(t *testing.T) {
			k := koanf.New(delim)
			require.NoError(t, k.Load(confmap.Provider(map[string]any{"timestamp": value}, delim), nil))

			want := time.Unix(0, 0)
			assert.Equal(t, want, k.Time("timestamp", time.RFC3339))
			assert.NotPanics(t, func() {
				assert.Equal(t, want, k.MustTime("timestamp", time.RFC3339))
			})
		})
	}
}

func TestTimeNativeValue(t *testing.T) {
	k := koanf.New(delim)
	require.NoError(t, k.Load(rawbytes.Provider([]byte("date = 2024-05-06T07:08:09.5+03:00")), toml.Parser()))

	want := time.Date(2024, 5, 6, 7, 8, 9, 5e8, time.FixedZone("", 3*60*60))
	assert.True(t, want.Equal(k.Time("date", time.RFC3339)))
	assert.True(t, want.Equal(k.Time("date", time.DateOnly)))
	assert.True(t, want.Equal(k.MustTime("date", time.DateOnly)))

	set := time.Date(2020, 1, 2, 3, 4, 5, 6, time.FixedZone("X", -7*60*60))
	require.NoError(t, k.Set("set", set))
	assert.Equal(t, set, k.Time("set", time.RFC3339))

	require.NoError(t, k.Set("zero", time.Time{}))
	assert.True(t, k.Time("zero", time.RFC3339).IsZero())
	assert.Panics(t, func() { k.MustTime("zero", time.RFC3339) })
}

func TestTimeEmptyStringer(t *testing.T) {
	k := koanf.New(delim)
	require.NoError(t, k.Set("date", &strings.Builder{}))
	assert.True(t, k.Time("date", "").IsZero())
	assert.Panics(t, func() { k.MustTime("date", "") })
}

func TestTimeStringLayout(t *testing.T) {
	k := koanf.New(delim)
	for _, c := range []struct {
		layout, value string
		want          time.Time
	}{
		{"20060102", "20240115", time.Date(2024, 1, 15, 0, 0, 0, 0, time.UTC)},
		{"200601", "202401", time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC)},
		{"2006", "2024", time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC)},
		{"150405", "093015", time.Date(0, 1, 1, 9, 30, 15, 0, time.UTC)},
		{"20060102", "1700000000", time.Unix(1700000000, 0)},
		{time.DateOnly, "2024-05-06", time.Date(2024, 5, 6, 0, 0, 0, 0, time.UTC)},
	} {
		require.NoError(t, k.Set("date", c.value))
		assert.Equal(t, c.want, k.Time("date", c.layout), c.value)
		assert.Equal(t, c.want, k.MustTime("date", c.layout), c.value)
	}

	require.NoError(t, k.Set("date", "not a date"))
	assert.True(t, k.Time("date", time.DateOnly).IsZero())
}

func TestMustGetTypes(t *testing.T) {
	assert := assert.New(t)
	for _, c := range cases {
		// String and bytes.
		assert.Panics(func() { c.koanf.MustBytes("xxxx") })
		assert.Equal([]byte("parent1"), c.koanf.MustBytes("parent1.name"))

		assert.Panics(func() { c.koanf.MustString("xxxx") })
		assert.Equal("parent1", c.koanf.MustString("parent1.name"))

		assert.Panics(func() { c.koanf.MustStrings("xxxx") })
		assert.Equal([]string{"red", "blue", "orange"}, c.koanf.MustStrings("orphan"))

		assert.Panics(func() { c.koanf.MustStringMap("xxxx") })
		assert.Panics(func() { c.koanf.MustStringMap("parent1.intmap") })
		assert.Equal(map[string]string{"key1": "val1", "key2": "val2", "key3": "val3"}, c.koanf.MustStringMap("parent1.strmap"))
		assert.Equal(map[string][]string{"key1": {"val1", "val2", "val3"}, "key2": {"val4", "val5"}}, c.koanf.MustStringsMap("parent1.strsmap"))

		// // Bools.
		assert.Panics(func() { c.koanf.MustBools("xxxx") })
		assert.Equal([]bool{true, false, true}, c.koanf.MustBools("bools"))
		assert.Equal([]bool{true, false, true}, c.koanf.MustBools("intbools"))
		assert.Equal([]bool{true, true, false}, c.koanf.MustBools("strbools"))

		assert.Panics(func() { c.koanf.MustBoolMap("xxxx") })
		assert.Equal(map[string]bool{"ok1": true, "ok2": true, "notok3": false}, c.koanf.MustBoolMap("parent1.boolmap"))
		assert.Equal(map[string]bool{"key1": true, "key2": true, "key3": true}, c.koanf.MustBoolMap("parent1.intmap"))

		// Others.
		assert.Panics(func() { c.koanf.MustDuration("xxxx") })
		assert.Equal(time.Duration(1234), c.koanf.MustDuration("parent1.id"))
		assert.Equal(time.Second*3, c.koanf.MustDuration("duration"))
		assert.Equal(time.Duration(-1234), c.koanf.MustDuration("negative_int"))

		assert.Panics(func() { c.koanf.MustTime("xxxx", "2006-01-02") })
		assert.Equal(time.Date(2019, 1, 1, 0, 0, 0, 0, time.UTC), c.koanf.MustTime("time", "2006-01-02"))

		// // Attempt to parse int=1234 as a Unix timestamp.
		assert.Panics(func() { c.koanf.MustTime("time", "2006") })
		assert.Equal(time.Date(1970, 1, 1, 0, 20, 34, 0, time.UTC), c.koanf.MustTime("parent1.id", "").UTC())
	}
}

func TestDelete(t *testing.T) {
	assert := assert.New(t)
	for _, c := range cases {
		c.koanf.Delete("parent2.child2.grandchild2")
		assert.Equal(false, c.koanf.Exists("parent2.child2.grandchild2.on"))
		assert.Equal(false, c.koanf.Exists("parent2.child2.grandchild2.ids.5"))
		assert.Equal(true, c.koanf.Exists("parent2.child2.name"))

		c.koanf.Delete("")
		assert.Equal(false, c.koanf.Exists("duration"))
		assert.Equal(false, c.koanf.Exists("empty"))
	}
}

func TestGetStringsMap(t *testing.T) {
	assert := assert.New(t)

	k := koanf.New(delim)

	k.Load(confmap.Provider(map[string]any{
		"str": map[string]string{
			"k1": "value",
		},
		"strs": map[string][]string{
			"k1": {"value"},
		},
		"iface": map[string]any{
			"k2": "value",
		},
		"ifaces": map[string][]any{
			"k2": {"value"},
		},
		"ifaces2": map[string]any{
			"k2": []any{"value"},
		},
		"ifaces3": map[string]any{
			"k2": []string{"value"},
		},
	}, "."), nil)
	assert.Equal(map[string]string{"k1": "value"}, k.StringMap("str"), "types don't match")
	assert.Equal(map[string]string{"k2": "value"}, k.StringMap("iface"), "types don't match")
	assert.Equal(map[string][]string{"k1": {"value"}}, k.StringsMap("strs"), "types don't match")
	assert.Equal(map[string][]string{"k2": {"value"}}, k.StringsMap("ifaces"), "types don't match")
	assert.Equal(map[string][]string{"k2": {"value"}}, k.StringsMap("ifaces2"), "types don't match")
	assert.Equal(map[string][]string{"k2": {"value"}}, k.StringsMap("ifaces3"), "types don't match")
}

func TestGetStringsMapEmptySlices(t *testing.T) {
	for _, tt := range []struct {
		name  string
		value any
	}{
		{"string_slices", map[string][]string{"empty": {}, "nil": nil}},
		{"interface_slices", map[string][]any{"empty": {}, "nil": nil}},
		{"interface_map", map[string]any{"empty": []any{}, "nil": []any(nil)}},
	} {
		t.Run(tt.name, func(t *testing.T) {
			k := koanf.New(delim)
			require.NoError(t, k.Set("lists", tt.value))
			want := map[string][]string{"empty": nil, "nil": nil}
			require.Equal(t, want, k.StringsMap("lists"))
			require.Equal(t, want, k.MustStringsMap("lists"))
		})
	}

	t.Run("json", func(t *testing.T) {
		k := koanf.New(delim)
		require.NoError(t, k.Load(rawbytes.Provider([]byte(`{"lists":{"empty":[],"populated":["value"]}}`)), json.Parser()))
		require.Equal(t, map[string][]string{"empty": nil, "populated": {"value"}}, k.StringsMap("lists"))
	})

	t.Run("invalid_element", func(t *testing.T) {
		k := koanf.New(delim)
		require.NoError(t, k.Set("lists", map[string][]any{"empty": {}, "invalid": {42}}))
		require.Empty(t, k.StringsMap("lists"))
		require.Panics(t, func() { k.MustStringsMap("lists") })
	})
}

func TestBoolsNativeSlice(t *testing.T) {
	assert := assert.New(t)

	k := koanf.New(delim)
	assert.NoError(k.Load(confmap.Provider(map[string]any{
		"bools": []bool{true, false, true},
	}, "."), nil))

	assert.Equal([]bool{true, false, true}, k.Bools("bools"))
}

func TestBoolsStringSlice(t *testing.T) {
	k := koanf.New(delim)
	require.NoError(t, k.Set("bools", []string{"true", "false", "1"}))
	assert.Equal(t, []bool{true, false, true}, k.Bools("bools"))
	require.NoError(t, k.Set("bools", []string{"true", "abc"}))
	assert.Empty(t, k.Bools("bools"))
}

func TestBoolsInvalidElement(t *testing.T) {
	k := koanf.New(delim)
	require.NoError(t, k.Load(confmap.Provider(map[string]any{
		"bools":   []any{"true", "notabool"},
		"boolmap": map[string]any{"ok": "true", "bad": "notabool"},
	}, delim), nil))

	assert.Empty(t, k.Bools("bools"))
	assert.Empty(t, k.BoolMap("boolmap"))

	// The same values loaded from JSON go through the same path.
	k2 := koanf.New(delim)
	require.NoError(t, k2.Load(rawbytes.Provider([]byte(`{"bools": ["true", "notabool"]}`)), json.Parser()))
	assert.Empty(t, k2.Bools("bools"))
}

func TestBoolMapNativeMap(t *testing.T) {
	for _, tt := range []struct {
		name  string
		value any
		get   func(*koanf.Koanf, string) any
	}{
		{"bool", map[string]bool{"a": true, "b": false}, func(k *koanf.Koanf, path string) any { return k.BoolMap(path) }},
		{"nil_bool", map[string]bool(nil), func(k *koanf.Koanf, path string) any { return k.BoolMap(path) }},
	} {
		t.Run(tt.name, func(t *testing.T) {
			k := koanf.New(delim)
			require.NoError(t, k.Load(confmap.Provider(map[string]any{"value": tt.value}, ""), nil))
			got := tt.get(k, "value")
			require.NotNil(t, got)
			if strings.HasPrefix(tt.name, "nil_") {
				assert.Empty(t, got)
				return
			}
			assert.Equal(t, tt.value, got)

			// Changing the returned map must not change the stored configuration.
			got.(map[string]bool)["a"] = false
			assert.Equal(t, tt.value, tt.get(k, "value"))
		})
	}
}

func TestMapKeysNativeMap(t *testing.T) {
	assert := assert.New(t)

	k := koanf.New(delim)
	assert.NoError(k.Load(confmap.Provider(map[string]any{
		"ints":    map[string]int64{"a": 1, "b": 2},
		"scalar":  42,
		"slice":   []string{"a"},
		"intKeys": map[int]string{1: "a"},
	}, "."), nil))

	assert.Equal([]string{"a", "b"}, k.MapKeys("ints"))
	assert.Equal([]string{}, k.MapKeys("scalar"))
	assert.Equal([]string{}, k.MapKeys("slice"))
	assert.Equal([]string{}, k.MapKeys("intKeys"))
}

// TestConcurrentLoadRaceCondition reproduces Issue #335
// Multiple goroutines calling k.Load() simultaneously
// This test should fail with "concurrent map writes" panic
func TestConcurrentLoadRaceCondition(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping race condition test in short mode")
	}

	k := koanf.New(".")

	// Number of concurrent goroutines
	numGoroutines := 10
	numLoadsPerGoroutine := 10

	var wg sync.WaitGroup

	// Channel to collect any panics
	panics := make(chan any, numGoroutines)

	for i := 0; i < numGoroutines; i++ {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()
			defer func() {
				if r := recover(); r != nil {
					panics <- r
				}
			}()

			for j := 0; j < numLoadsPerGoroutine; j++ {
				// Create different configs to load
				config := map[string]any{
					fmt.Sprintf("key_%d_%d", id, j): fmt.Sprintf("value_%d_%d", id, j),
					"common":                        fmt.Sprintf("common_%d_%d", id, j),
				}

				// This should trigger concurrent map writes
				err := k.Load(confmap.Provider(config, "."), nil)
				if err != nil {
					t.Errorf("Load failed: %v", err)
				}

				// Small delay to increase chance of race
				time.Sleep(time.Microsecond)
			}
		}(i)
	}

	wg.Wait()
	close(panics)

	// Check if we got any panics (which indicates the race condition)
	panicCount := 0
	for p := range panics {
		panicCount++
		t.Logf("Concurrent Load panic: %v", p)
	}

	if panicCount > 0 {
		t.Errorf("Race condition detected: got %d panics from concurrent Load operations", panicCount)
	}
}

// TestConcurrentReadWriteMix tests mixed concurrent reads and writes
// This should expose various race conditions with inconsistent reads
func TestConcurrentReadWriteMix(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping race condition test in short mode")
	}

	k := koanf.New(".")

	// Initialize with some data
	k.Load(confmap.Provider(map[string]any{
		"test.key": "initial",
		"counter":  0,
	}, "."), nil)

	done := make(chan struct{})
	var wg sync.WaitGroup

	// Start multiple reader goroutines
	for i := 0; i < 5; i++ {
		wg.Add(1)
		go func(readerID int) {
			defer wg.Done()
			readCount := 0
			for {
				select {
				case <-done:
					t.Logf("Reader %d: performed %d reads", readerID, readCount)
					return
				default:
					// Mix different types of reads
					_ = k.String("test.key")
					_ = k.Int("counter")
					_ = k.Keys()
					_ = k.All()
					readCount++
					time.Sleep(time.Microsecond)
				}
			}
		}(i)
	}

	// Start multiple writer goroutines
	for i := 0; i < 3; i++ {
		wg.Add(1)
		go func(writerID int) {
			defer wg.Done()
			writeCount := 0
			for {
				select {
				case <-done:
					t.Logf("Writer %d: performed %d writes", writerID, writeCount)
					return
				default:
					// Mix different types of writes
					config := map[string]any{
						"test.key": fmt.Sprintf("writer-%d-count-%d", writerID, writeCount),
						"counter":  writeCount,
						fmt.Sprintf("dynamic.key.%d", writeCount): writerID,
					}
					k.Load(confmap.Provider(config, "."), nil)
					writeCount++
					time.Sleep(time.Microsecond)
				}
			}
		}(i)
	}

	// Let the race run for a short time
	time.Sleep(50 * time.Millisecond)
	close(done)
	wg.Wait()

	t.Log("Concurrent read/write test completed - check for race detector warnings")
}

// TestConcurrentEdgeCases tests concurrent access to edge case methods
func TestConcurrentEdgeCases(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping race condition test in short mode")
	}

	k := koanf.New(".")
	k.Load(confmap.Provider(map[string]any{
		"parent": map[string]any{
			"child": "value",
		},
		"list": []any{"a", "b", "c"},
	}, "."), nil)

	done := make(chan struct{})
	var wg sync.WaitGroup

	// Test concurrent Cut operations
	wg.Add(1)
	go func() {
		defer wg.Done()
		for {
			select {
			case <-done:
				return
			default:
				_ = k.Cut("parent")
				time.Sleep(time.Microsecond)
			}
		}
	}()

	// Test concurrent Copy operations
	wg.Add(1)
	go func() {
		defer wg.Done()
		for {
			select {
			case <-done:
				return
			default:
				_ = k.Copy()
				time.Sleep(time.Microsecond)
			}
		}
	}()

	// Test concurrent MapKeys access
	wg.Add(1)
	go func() {
		defer wg.Done()
		for {
			select {
			case <-done:
				return
			default:
				_ = k.MapKeys("parent")
				time.Sleep(time.Microsecond)
			}
		}
	}()

	// Test concurrent modifications
	wg.Add(1)
	go func() {
		defer wg.Done()
		count := 0
		for {
			select {
			case <-done:
				return
			default:
				k.Set(fmt.Sprintf("dynamic.%d", count), count)
				count++
				time.Sleep(time.Microsecond)
			}
		}
	}()

	time.Sleep(30 * time.Millisecond)
	close(done)
	wg.Wait()

	t.Log("Concurrent edge cases test completed - check for race detector warnings")
}

// TestNoDeadlock verifies that our locking patterns don't cause deadlocks
// Tests concurrent reads and writes with various method combinations
func TestNoDeadlock(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping deadlock test in short mode")
	}

	k := koanf.New(".")
	k.Load(confmap.Provider(map[string]any{
		"parent": map[string]any{
			"child": "value",
			"count": 42,
		},
		"list": []any{"a", "b", "c"},
	}, "."), nil)

	// Test duration
	testDuration := 500 * time.Millisecond

	var wg sync.WaitGroup
	done := make(chan struct{})

	// Start multiple reader goroutines with different read patterns
	for i := 0; i < 3; i++ {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()
			readCount := 0
			for {
				select {
				case <-done:
					t.Logf("Reader %d completed %d operations", id, readCount)
					return
				default:
					// Mix different read operations
					_ = k.Get("parent.child")
					_ = k.Keys()
					_ = k.All()
					_ = k.Raw()
					_ = k.Exists("parent")
					_ = k.Sprint() // This internally uses RLock and avoids calling Keys()
					_ = k.KeyMap()
					_ = k.MapKeys("parent")

					// Test methods that call other locked methods
					_ = k.Cut("parent") // Calls Get()
					_ = k.Copy()        // Calls Cut() → Get()

					readCount++
					if readCount%100 == 0 {
						time.Sleep(time.Microsecond)
					}
				}
			}
		}(i)
	}

	// Start writer goroutines with different write patterns
	for i := 0; i < 2; i++ {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()
			writeCount := 0
			for {
				select {
				case <-done:
					t.Logf("Writer %d completed %d operations", id, writeCount)
					return
				default:
					// Mix different write operations
					k.Set(fmt.Sprintf("writer_%d.key", id), writeCount)
					k.Delete("nonexistent") // Should be safe

					// Load new data
					newData := map[string]any{
						fmt.Sprintf("load_%d", writeCount): id,
						"nested": map[string]any{
							"value": writeCount,
						},
					}
					k.Load(confmap.Provider(newData, "."), nil)

					// Merge operations
					other := koanf.New(".")
					other.Set("merge_key", writeCount)
					k.Merge(other)

					writeCount++
					if writeCount%50 == 0 {
						time.Sleep(time.Microsecond)
					}
				}
			}
		}(i)
	}

	// Run the test for specified duration
	time.Sleep(testDuration)
	close(done)

	// Use a timeout to detect deadlocks
	waitChan := make(chan struct{})
	go func() {
		wg.Wait()
		close(waitChan)
	}()

	select {
	case <-waitChan:
		t.Log("Deadlock test completed successfully - no deadlocks detected")
	case <-time.After(5 * time.Second):
		t.Fatal("DEADLOCK DETECTED: Goroutines did not complete within timeout")
	}
}

// TestGetNilPointer tests Get()'ing nil pointers.
func TestGetNilPointer(t *testing.T) {
	assert := assert.New(t)
	k := koanf.New(".")

	type test struct {
		Name string
	}
	var nt *test
	assert.Nil(k.Set("key", nt))
	assert.True(k.Exists("key"))
	got := k.Get("key")
	assert.Nil(got)
	_, ok := got.(*test)
	assert.True(ok, "expected type *test, got %T", got)

	// Test nil value.
	assert.Nil(k.Set("val", nil))
	assert.Nil(k.Get("val"))

	// Test slice.
	var s *[]string
	assert.Nil(k.Set("slice", s))
	gotSlice := k.Get("slice")
	assert.Nil(gotSlice)
	_, ok = gotSlice.(*[]string)
	assert.True(ok, "expected type *[]string, got %T", gotSlice)
}

func TestCutCopySlicesRetainConf(t *testing.T) {
	// Cut/Copy/Slices rebuild the instance, and used to carry only the delim,
	// silently dropping StrictMerge and anything else in Conf.
	newStrict := func() *koanf.Koanf {
		k := koanf.NewWithConf(koanf.Conf{Delim: ".", StrictMerge: true})
		require.NoError(t, k.Load(confmap.Provider(map[string]any{
			"a":         "str",
			"list":      []any{map[string]any{"a": "str"}},
			"typedList": []map[string]any{{"a": "str"}},
		}, "."), nil))
		return k
	}

	conflicting := confmap.Provider(map[string]any{"a": 1}, ".")

	assert.Error(t, newStrict().Copy().Load(conflicting, nil), "Copy() lost StrictMerge")
	assert.Error(t, newStrict().Cut("").Load(conflicting, nil), "Cut() lost StrictMerge")

	for _, path := range []string{"list", "typedList"} {
		t.Run(path, func(t *testing.T) {
			sl := newStrict().Slices(path)
			require.Len(t, sl, 1, "expected exactly one slice")
			assert.Error(t, sl[0].Load(conflicting, nil), "Slices() lost StrictMerge")
		})
	}
}

func TestMapKeysNested(t *testing.T) {
	k := koanf.New(".")
	require.NoError(t, k.Load(confmap.Provider(map[string]any{
		"services.web.port": 8080,
		"services.db.port":  5432,
		"version":           1,
	}, "."), nil))

	assert.Equal(t, []string{"services", "version"}, k.MapKeys(""))
	keys := k.MapKeys("services")
	require.Equal(t, []string{"db", "web"}, keys)
	keys[0] = "other"
	assert.Equal(t, []string{"db", "web"}, k.MapKeys("services"))
	k.Delete("services.db")
	assert.Equal(t, []string{"web"}, k.MapKeys("services"))
}

func BenchmarkMapKeys(b *testing.B) {
	services := make(map[string]any)
	for i := 0; i < 50; i++ {
		services[fmt.Sprintf("service-%02d", i)] = map[string]any{
			"port":    8000 + i,
			"enabled": true,
			"timeout": "5s",
		}
	}
	k := koanf.New(".")
	require.NoError(b, k.Set("services", services))
	for _, path := range []string{"", "services"} {
		b.Run("path="+path, func(b *testing.B) {
			b.ReportAllocs()
			for i := 0; i < b.N; i++ {
				k.MapKeys(path)
			}
		})
	}
}
