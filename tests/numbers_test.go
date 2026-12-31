package koanf_test

import (
	"encoding/json"
	"fmt"
	"math"
	"strconv"
	"strings"
	"testing"

	"github.com/knadh/koanf/providers/confmap"
	"github.com/knadh/koanf/providers/file"
	"github.com/knadh/koanf/providers/posflag"
	"github.com/knadh/koanf/v2"
	"github.com/spf13/pflag"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestIntGettersNativeRange(t *testing.T) {
	for _, value := range []int64{math.MinInt32, math.MaxInt32, math.MinInt32 - 1, math.MaxInt32 + 1, 1<<32 + 1} {
		t.Run(strconv.FormatInt(value, 10), func(t *testing.T) {
			k := koanf.New(".")
			require.NoError(t, k.Load(confmap.Provider(map[string]any{
				"scalar": value,
				"text":   fmt.Sprint(value),
				"slice":  []int64{1, value},
				"texts":  []string{"1", fmt.Sprint(value)},
				"mixed":  []any{1, value},
				"map":    map[string]int64{"value": value},
			}, "."), nil))

			if strconv.IntSize == 32 && (value < math.MinInt32 || value > math.MaxInt32) {
				assert.Zero(t, k.Int("scalar"))
				assert.Zero(t, k.Int("text"))
				assert.Empty(t, k.Ints("slice"))
				assert.Empty(t, k.Ints("texts"))
				assert.Empty(t, k.Ints("mixed"))
				assert.Empty(t, k.IntMap("map"))
				assert.Panics(t, func() { k.MustInt("scalar") })
				assert.Panics(t, func() { k.MustInts("slice") })
				assert.Panics(t, func() { k.MustIntMap("map") })
			} else {
				assert.Equal(t, int(value), k.Int("scalar"))
				assert.Equal(t, int(value), k.Int("text"))
				assert.Equal(t, []int{1, int(value)}, k.Ints("slice"))
				assert.Equal(t, []int{1, int(value)}, k.Ints("texts"))
				assert.Equal(t, []int{1, int(value)}, k.Ints("mixed"))
				assert.Equal(t, map[string]int{"value": int(value)}, k.IntMap("map"))
			}
			assert.Equal(t, value, k.Int64("scalar"))
		})
	}
}

func TestGetNumbers(t *testing.T) {
	assert := assert.New(t)
	for _, c := range cases {
		c.koanf = koanf.New(delim)
		require.NoError(t, c.koanf.Load(file.Provider(c.file), c.parser))

		// Int.
		assert.Equal(int64(0), c.koanf.Int64("xxxx"))
		assert.Equal(int64(1234), c.koanf.Int64("parent1.id"))

		assert.Equal(int(0), c.koanf.Int("xxxx"))
		assert.Equal(int(1234), c.koanf.Int("parent1.id"))

		assert.Equal([]int64{}, c.koanf.Int64s("xxxx"))
		assert.Equal([]int64{1, 2, 3}, c.koanf.Int64s("parent1.child1.grandchild1.ids"))

		assert.Equal(map[string]int64{"key1": 1, "key2": 1, "key3": 1}, c.koanf.Int64Map("parent1.intmap"))
		assert.Equal(map[string]int64{}, c.koanf.Int64Map("parent1.boolmap"))
		assert.Equal(map[string]int64{}, c.koanf.Int64Map("xxxx"))
		assert.Equal(map[string]int64{"key1": 1, "key2": 1, "key3": 1}, c.koanf.Int64Map("parent1.floatmap"))

		assert.Equal([]int{1, 2, 3}, c.koanf.Ints("parent1.child1.grandchild1.ids"))
		assert.Equal([]int{}, c.koanf.Ints("xxxx"))

		assert.Equal(map[string]int{"key1": 1, "key2": 1, "key3": 1}, c.koanf.IntMap("parent1.intmap"))
		assert.Equal(map[string]int{}, c.koanf.IntMap("parent1.boolmap"))
		assert.Equal(map[string]int{}, c.koanf.IntMap("xxxx"))

		// Float.
		assert.Equal(float64(0), c.koanf.Float64("xxx"))
		assert.Equal(float64(1234), c.koanf.Float64("parent1.id"))

		assert.Equal([]float64{}, c.koanf.Float64s("xxxx"))
		assert.Equal([]float64{1, 2, 3}, c.koanf.Float64s("parent1.child1.grandchild1.ids"))

		assert.Equal(map[string]float64{"key1": 1, "key2": 1, "key3": 1}, c.koanf.Float64Map("parent1.intmap"))
		assert.Equal(map[string]float64{"key1": 1.1, "key2": 1.2, "key3": 1.3}, c.koanf.Float64Map("parent1.floatmap"))
		assert.Equal(map[string]float64{}, c.koanf.Float64Map("parent1.boolmap"))
		assert.Equal(map[string]float64{}, c.koanf.Float64Map("xxxx"))
	}
}

func TestMustGetNumbers(t *testing.T) {
	assert := assert.New(t)
	for _, c := range cases {
		c.koanf = koanf.New(delim)
		require.NoError(t, c.koanf.Load(file.Provider(c.file), c.parser))

		// Int.
		assert.Panics(func() { c.koanf.MustInt64("xxxx") })
		assert.Equal(int64(1234), c.koanf.MustInt64("parent1.id"))
		assert.Equal(int64(-1234), c.koanf.MustInt64("negative_int"))

		assert.Panics(func() { c.koanf.MustInt("xxxx") })
		assert.Equal(int(1234), c.koanf.MustInt("parent1.id"))
		assert.Equal(int(-1234), c.koanf.MustInt("negative_int"))

		assert.Panics(func() { c.koanf.MustInt64s("xxxx") })
		assert.Equal([]int64{1, 2, 3}, c.koanf.MustInt64s("parent1.child1.grandchild1.ids"))

		assert.Panics(func() { c.koanf.MustInt64Map("xxxx") })
		assert.Equal(map[string]int64{"key1": 1, "key2": 1, "key3": 1}, c.koanf.MustInt64Map("parent1.intmap"))

		assert.Panics(func() { c.koanf.MustInt64Map("parent1.boolmap") })
		assert.Equal(map[string]int64{"key1": 1, "key2": 1, "key3": 1}, c.koanf.MustInt64Map("parent1.floatmap"))

		assert.Panics(func() { c.koanf.MustInts("xxxx") })
		assert.Equal([]int{1, 2, 3}, c.koanf.MustInts("parent1.child1.grandchild1.ids"))

		assert.Panics(func() { c.koanf.MustIntMap("xxxx") })
		assert.Panics(func() { c.koanf.MustIntMap("parent1.boolmap") })
		assert.Equal(map[string]int{"key1": 1, "key2": 1, "key3": 1}, c.koanf.MustIntMap("parent1.intmap"))

		// Float.
		assert.Panics(func() { c.koanf.MustFloat64("xxxx") })
		assert.Equal(float64(1234), c.koanf.MustFloat64("parent1.id"))

		assert.Panics(func() { c.koanf.MustFloat64s("xxxx") })
		assert.Equal([]float64{1, 2, 3}, c.koanf.MustFloat64s("parent1.child1.grandchild1.ids"))

		assert.Panics(func() { c.koanf.MustFloat64Map("xxxx") })
		assert.Panics(func() { c.koanf.MustFloat64Map("parent1.boolmap") })
		assert.Equal(map[string]float64{"key1": 1.1, "key2": 1.2, "key3": 1.3}, c.koanf.MustFloat64Map("parent1.floatmap"))
		assert.Equal(map[string]float64{"key1": 1, "key2": 1, "key3": 1}, c.koanf.MustFloat64Map("parent1.intmap"))
	}
}

// TestConvertInt64 tests various int64 conversion/overflow scenarios.
func TestConvertInt64(t *testing.T) {
	assert := assert.New(t)
	k := koanf.New(delim)

	assert.Nil(k.Load(confmap.Provider(map[string]any{
		// Good values.
		"int64":     int64(math.MaxInt64),
		"uint64":    uint64(math.MaxInt64),
		"strmaxint": "9223372036854775807",
		"strminint": "-9223372036854775808",
		"str2p53":   "9007199254740993",
		"float":     1.9,
		"minfloat":  float64(math.MinInt64),
		"strfloat":  "3.7",
		"sci":       "100000000000000000000e-20",
		"decimal":   json.Number("-100000000000000000000.0E-20"),

		// Overflows.
		"bigfloat":  float64(math.MaxInt64),
		"hugefloat": 1e300,
		"neghuge":   -1e300,
		"inf":       math.Inf(1),
		"neginf":    math.Inf(-1),
		"nan":       math.NaN(),
		"biguint64": uint64(math.MaxInt64) + 1,
	}, delim), nil))

	assert.Equal(int64(math.MaxInt64), k.Int64("int64"))
	assert.Equal(int64(math.MaxInt64), k.Int64("uint64"))
	assert.Equal(int64(math.MaxInt64), k.Int64("strmaxint"))
	assert.Equal(int64(math.MinInt64), k.Int64("strminint"))
	assert.Equal(int64(9007199254740993), k.Int64("str2p53"))
	assert.Equal(int64(1), k.Int64("float"))
	assert.Equal(int64(math.MinInt64), k.Int64("minfloat"))
	assert.Equal(int64(3), k.Int64("strfloat"))
	assert.Equal(int64(1), k.Int64("sci"))
	assert.Equal(int64(-1), k.Int64("decimal"))

	// Out of range must return 0 and not a wrapped value.
	for _, key := range []string{"bigfloat", "hugefloat", "neghuge", "inf", "neginf", "nan", "biguint64"} {
		assert.Equal(int64(0), k.Int64(key), "Int64(%q) must be 0", key)
	}
}

func TestInt64StringOverflow(t *testing.T) {
	for _, s := range []string{"-9223372036854775809", "9223372036854775808"} {
		for _, v := range []any{s, json.Number(s)} {
			k := koanf.New(delim)
			require.NoError(t, k.Set("value", v))
			require.NoError(t, k.Set("slice", []any{1, v}))
			require.NoError(t, k.Set("map", map[string]any{"n": v}))

			assert.Zero(t, k.Int64("value"))
			assert.Panics(t, func() { k.MustInt64("value") })
			assert.Empty(t, k.Int64s("slice"))
			assert.Empty(t, k.Int64Map("map"))
		}
	}
}

func TestNumberGettersNativeMaps(t *testing.T) {
	for _, tt := range []struct {
		name  string
		value any
		get   func(*koanf.Koanf, string) any
	}{
		{"int", map[string]int{"a": 1, "b": 2}, func(k *koanf.Koanf, path string) any { return k.IntMap(path) }},
		{"int64", map[string]int64{"a": 1 << 54, "b": -2}, func(k *koanf.Koanf, path string) any { return k.Int64Map(path) }},
		{"float64", map[string]float64{"a": 1.5, "b": -2.5}, func(k *koanf.Koanf, path string) any { return k.Float64Map(path) }},
		{"nil_int", map[string]int(nil), func(k *koanf.Koanf, path string) any { return k.IntMap(path) }},
		{"nil_int64", map[string]int64(nil), func(k *koanf.Koanf, path string) any { return k.Int64Map(path) }},
		{"nil_float64", map[string]float64(nil), func(k *koanf.Koanf, path string) any { return k.Float64Map(path) }},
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
			switch mp := got.(type) {
			case map[string]int:
				mp["a"] = 0
			case map[string]int64:
				mp["a"] = 0
			case map[string]float64:
				mp["a"] = 0
			}
			assert.Equal(t, tt.value, tt.get(k, "value"))
		})
	}
}

func TestFloat64IntegerCollections(t *testing.T) {
	k := koanf.New(delim)
	require.NoError(t, k.Load(confmap.Provider(map[string]any{
		"ints":     []int{1, 2, 3},
		"int64s":   []int64{4, 5, 6},
		"anys":     []any{7, 8, 9},
		"intmap":   map[string]int{"a": 1, "b": 2},
		"int64map": map[string]int64{"a": 3, "b": 4},
	}, ""), nil))

	assert.Equal(t, []float64{1, 2, 3}, k.MustFloat64s("ints"))
	assert.Equal(t, []float64{4, 5, 6}, k.MustFloat64s("int64s"))
	assert.Equal(t, []float64{7, 8, 9}, k.Float64s("anys"))

	got := k.Float64Map("intmap")
	require.Equal(t, map[string]float64{"a": 1, "b": 2}, got)
	assert.Equal(t, map[string]float64{"a": 3, "b": 4}, k.Float64Map("int64map"))
	got["a"] = 99
	assert.Equal(t, float64(1), k.Float64Map("intmap")["a"])
}

func TestNumberGettersStringSlices(t *testing.T) {
	k := koanf.New(delim)
	require.NoError(t, k.Load(confmap.Provider(map[string]any{
		"ints":    []string{"80", "443"},
		"floats":  []string{"0.5", "1.5"},
		"invalid": []string{"80", "abc"},
	}, delim), nil))

	assert.Equal(t, []int{80, 443}, k.Ints("ints"))
	assert.Equal(t, []int64{80, 443}, k.Int64s("ints"))
	assert.Equal(t, []float64{0.5, 1.5}, k.Float64s("floats"))

	// A single invalid element makes the whole slice invalid, as with []any.
	assert.Empty(t, k.Ints("invalid"))
	assert.Empty(t, k.Int64s("invalid"))
	assert.Empty(t, k.Float64s("invalid"))
	assert.Panics(t, func() { k.MustInts("invalid") })
}

func TestFloat64Overflow(t *testing.T) {
	for _, value := range []string{"1e1000", "-1e1000"} {
		t.Run(value, func(t *testing.T) {
			k := koanf.New(delim)
			require.NoError(t, k.Set("number", value))
			assert.Equal(t, float64(0), k.Float64("number"))
			assert.Panics(t, func() { k.MustFloat64("number") })
		})
	}
}

func TestOtherIntSliceTypes(t *testing.T) {
	for _, val := range []any{
		[]int8{1, 2}, []int16{1, 2}, []int32{1, 2},
		[]uint{1, 2}, []uint16{1, 2}, []uint32{1, 2}, []uint64{1, 2},
	} {
		t.Run(fmt.Sprintf("%T", val), func(t *testing.T) {
			k := koanf.New(".")
			require.NoError(t, k.Set("v", val))

			assert.Equal(t, []int{1, 2}, k.Ints("v"))
			assert.Equal(t, []int64{1, 2}, k.Int64s("v"))
			assert.Equal(t, []float64{1, 2}, k.Float64s("v"))
		})
	}
}

func TestIntSliceOverflowUint64(t *testing.T) {
	k := koanf.New(".")
	require.NoError(t, k.Set("v", []uint64{1, math.MaxUint64}))

	assert.Empty(t, k.Ints("v"))
	assert.Empty(t, k.Int64s("v"))
}

func TestPosflagIntSlices(t *testing.T) {
	f := pflag.NewFlagSet("test", pflag.ContinueOnError)
	f.UintSlice("ports", nil, "")
	f.Int32Slice("ids", nil, "")
	require.NoError(t, f.Parse([]string{"--ports=80,443", "--ids=3,4"}))

	k := koanf.New(".")
	require.NoError(t, k.Load(posflag.Provider(f, ".", k), nil))

	assert.Equal(t, []int{80, 443}, k.Ints("ports"))
	assert.Equal(t, []int64{3, 4}, k.Int64s("ids"))
}
