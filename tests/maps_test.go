package koanf_test

import (
	"encoding/json"
	"testing"

	"github.com/knadh/koanf/maps"
	"github.com/stretchr/testify/assert"
)

var testMap = map[string]any{
	"parent": map[string]any{
		"child": map[string]any{
			"key":          123,
			"key.with.dot": 456,
		},
	},
	"top":   789,
	"empty": map[string]any{},
}
var testMap2 = map[string]any{
	"list": []any{
		map[string]any{
			"child": map[string]any{
				"key": 123,
			},
		},
		map[string]any{
			"child": map[string]any{
				"key": 123,
			},
		},
	},
	"parent": map[string]any{
		"child": map[string]any{
			"key": 123,
		},
	},
	"top":   789,
	"empty": map[string]any{},
}

var testMap3 = map[string]any{
	"list": []any{
		map[string]any{
			"child": map[string]any{
				"key": 123,
				"child": map[string]any{
					"key": 123,
					"child": map[string]any{
						"key": 123,
						"child": map[string]any{
							"key": 123,
							"child": map[string]any{
								"key": 123,
								"child": map[string]any{
									"key": 123,
									"child": map[string]any{
										"key": 123,
									},
								},
							},
						},
					},
				},
			},
		},
		map[string]any{
			"child": map[string]any{
				"key": 123,
				"child": map[string]any{
					"key": 123,
				},
			},
		},
	},
	"parent": map[string]any{
		"child": map[string]any{
			"key": 123,
			"child": map[string]any{
				"key": 123,
				"child": map[string]any{
					"key": 123,
					"child": map[string]any{
						"key": 123,
						"child": map[string]any{
							"key": 123,
						},
					},
				},
			},
		},
	},
	"top": 789,
	"child": map[string]any{
		"key": 123,
		"child": map[string]any{
			"key": 123,
		},
	},
	"empty": map[string]any{},
}

func TestFlatten(t *testing.T) {
	f, k := maps.Flatten(testMap, nil, delim)
	assert.Equal(t, map[string]any{
		"parent.child.key":          123,
		"parent.child.key.with.dot": 456,
		"top":                       789,
		"empty":                     map[string]any{},
	}, f)
	assert.Equal(t, map[string][]string{
		"parent.child.key":          {"parent", "child", "key"},
		"parent.child.key.with.dot": {"parent", "child", "key.with.dot"},
		"top":                       {"top"},
		"empty":                     {"empty"},
	}, k)
}

func BenchmarkFlatten(b *testing.B) {
	for n := 0; n < b.N; n++ {
		maps.Flatten(testMap3, nil, delim)
	}
}

func TestUnflatten(t *testing.T) {
	m, _ := maps.Flatten(testMap, nil, delim)
	um := maps.Unflatten(m, delim)
	assert.NotEqual(t, um, testMap)

	m, _ = maps.Flatten(testMap2, nil, delim)
	um = maps.Unflatten(m, delim)
	assert.Equal(t, um, testMap2)
}

func TestUnflattenNestedOrder(t *testing.T) {
	for _, c := range []struct {
		name string
		in   map[string]any
		want map[string]any
	}{
		{
			"scalar and nested",
			map[string]any{"parent": 1, "parent.child": 2},
			map[string]any{"parent": map[string]any{"child": 2}},
		},
		{
			"prefix skips one level",
			map[string]any{"parent": 1, "parent.child.key": 2},
			map[string]any{"parent": map[string]any{"child": map[string]any{"key": 2}}},
		},
		{
			"three keys in one path",
			map[string]any{"parent": 1, "parent.child": 2, "parent.child.key": 3},
			map[string]any{"parent": map[string]any{"child": map[string]any{"key": 3}}},
		},
		{
			"colliding key has a typed nil map",
			map[string]any{"parent": map[string]any(nil), "parent.child": 2},
			map[string]any{"parent": map[string]any{"child": 2}},
		},
		{
			"colliding key already has a map",
			map[string]any{"parent": map[string]any{"other": 1}, "parent.child": 2},
			map[string]any{"parent": map[string]any{"other": 1, "child": 2}},
		},
	} {
		t.Run(c.name, func(t *testing.T) {
			for range 100 {
				assert.Equal(t, c.want, maps.Unflatten(c.in, delim))
			}
		})
	}
}

func TestUnflattenNoDelim(t *testing.T) {
	in := map[string]any{"parent": 1, "parent.child": 2}
	assert.Equal(t, in, maps.Unflatten(in, ""))
}

func TestIntfaceKeysToStrings(t *testing.T) {
	m := map[string]any{
		"list": []any{
			map[any]any{
				"child": map[any]any{
					"key": 123,
				},
			},
			map[any]any{
				"child": map[any]any{
					"key": 123,
				},
			},
		},
		"parent": map[any]any{
			"child": map[any]any{
				"key": 123,
			},
		},
		"top":   789,
		"empty": map[any]any{},
	}
	maps.IntfaceKeysToStrings(m)
	assert.Equal(t, testMap2, m)
}

func TestIntfaceKeysToStringsNestedSlice(t *testing.T) {
	m := map[string]any{
		"typed": []map[string]any{nil, {"labels": map[any]any{"team": "blue"}}},
		"rows": []any{
			[]any{
				map[any]any{"name": "a"},
			},
		},
	}
	maps.IntfaceKeysToStrings(m)

	assert.Equal(t, map[string]any{
		"typed": []map[string]any{nil, {"labels": map[string]any{"team": "blue"}}},
		"rows": []any{
			[]any{
				map[string]any{"name": "a"},
			},
		},
	}, m)

	// the point of the conversion is that the result is serialisable
	_, err := json.Marshal(m)
	assert.NoError(t, err)
}

func TestMapMergeNilNestedMap(t *testing.T) {
	src := map[string]any{"parent": map[string]any{"child": 1}}
	dst := map[string]any{"parent": map[string]any(nil)}
	maps.Merge(src, dst)
	assert.Equal(t, src, dst)

	dst = map[string]any{"parent": map[string]any(nil)}
	assert.NoError(t, maps.MergeStrict(src, dst))
	assert.Equal(t, src, dst)
}

func TestMapMergeEmptyIntoNil(t *testing.T) {
	src := map[string]any{"parent": map[string]any{}}
	dst := map[string]any{"parent": map[string]any(nil)}
	maps.Merge(src, dst)
	assert.Equal(t, map[string]any(nil), dst["parent"])

	dst = map[string]any{"parent": map[string]any(nil)}
	assert.NoError(t, maps.MergeStrict(src, dst))
	assert.Equal(t, map[string]any(nil), dst["parent"])
}

func TestMapMerge(t *testing.T) {
	m1 := map[string]any{
		"parent": map[string]any{
			"child": map[string]any{
				"key": 123,
			},
			"child2": map[string]any{
				"key": 123,
			},
		},
		"top":   789,
		"empty": map[string]any{},
		"key":   1,
	}
	m2 := map[string]any{
		"parent": map[string]any{
			"child": map[string]any{
				"key": 456,
				"val": 789,
			},
		},
		"child": map[string]any{
			"key": 456,
		},
		"newtop": 999,
		"empty":  []int{1, 2, 3},
		"key":    "string",
	}
	maps.Merge(m2, m1)

	out := map[string]any{
		"parent": map[string]any{
			"child": map[string]any{
				"key": 456,
				"val": 789,
			},
			"child2": map[string]any{
				"key": 123,
			},
		},
		"child": map[string]any{
			"key": 456,
		},
		"top":    789,
		"newtop": 999,
		"empty":  []int{1, 2, 3},
		"key":    "string",
	}
	assert.Equal(t, out, m1)
}

func TestMapMerge2(t *testing.T) {
	src := map[string]any{
		"globals": map[string]any{
			"features": map[string]any{
				"testing": map[string]any{
					"enabled": false,
				},
			},
		},
	}

	dest := map[string]any{
		"globals": map[string]any{
			"features": map[string]any{
				"testing": map[string]any{
					"enabled":    true,
					"anotherKey": "value",
				},
			},
		},
	}

	maps.Merge(src, dest)
}

func TestMergeStrict(t *testing.T) {
	m1 := map[string]any{
		"parent": map[string]any{
			"child": map[string]any{
				"key": "123",
			},
			"child2": map[string]any{
				"key": 123,
			},
		},
		"top":   789,
		"empty": []int{},
		"key":   1,
	}
	m2 := map[string]any{
		"parent": map[string]any{
			"child": map[string]any{
				"key": 456,
				"val": 789,
			},
		},
		"child": map[string]any{
			"key": 456,
		},
		"newtop": 999,
		"empty":  []int{1, 2, 3},
		"key":    "string",
	}
	err := maps.MergeStrict(m2, m1)
	assert.Error(t, err)
}

func TestMergeStrictErrorKey(t *testing.T) {
	// The type-mismatch error must name the full path to the conflicting key,
	// including the leaf. Previously it reported the parent path, which left
	// the key blank for a top-level conflict and dropped the leaf for nested
	// ones.
	err := maps.MergeStrict(
		map[string]any{"key": "string"},
		map[string]any{"key": 1},
	)
	if assert.Error(t, err) {
		assert.Contains(t, err.Error(), "incorrect types at key key,")
	}

	err = maps.MergeStrict(
		map[string]any{"parent": map[string]any{"child": map[string]any{"key": "string"}}},
		map[string]any{"parent": map[string]any{"child": map[string]any{"key": 1}}},
	)
	if assert.Error(t, err) {
		assert.Contains(t, err.Error(), "incorrect types at key parent.child.key,")
	}
}

func TestMergeStrictScalarVsMap(t *testing.T) {
	// A type mismatch must be reported regardless of which side is the map.
	// Previously, a scalar in the target overwritten by an incoming map was
	// silently accepted, while the reverse (map overwritten by a scalar) errored.

	// Incoming map over an existing scalar must error.
	err := maps.MergeStrict(
		map[string]any{"key": map[string]any{"child": 2}},
		map[string]any{"key": 1},
	)
	if assert.Error(t, err) {
		assert.Contains(t, err.Error(), "incorrect types at key key,")
	}

	// Incoming scalar over an existing map must error (existing behaviour).
	err = maps.MergeStrict(
		map[string]any{"key": 1},
		map[string]any{"key": map[string]any{"child": 2}},
	)
	if assert.Error(t, err) {
		assert.Contains(t, err.Error(), "incorrect types at key key,")
	}
}

func TestMapDelete(t *testing.T) {
	testMap := map[string]any{
		"parent": map[string]any{
			"child": map[string]any{
				"key":          123,
				"key.with.dot": 456,
			},
		},
		"top":   789,
		"empty": map[string]any{},
	}
	testMap2 := map[string]any{
		"list": []any{
			map[string]any{
				"child": map[string]any{
					"key": 123,
				},
			},
			map[string]any{
				"child": map[string]any{
					"key": 123,
				},
			},
		},
		"parent": map[string]any{
			"child": map[string]any{
				"key": 123,
			},
		},
		"top":   789,
		"empty": map[string]any{},
	}

	maps.Delete(testMap, []string{"parent", "child"})
	assert.Equal(t, map[string]any{
		"top":   789,
		"empty": map[string]any{},
	}, testMap)

	maps.Delete(testMap2, []string{"list"})
	maps.Delete(testMap2, []string{"empty"})
	assert.Equal(t, map[string]any{
		"parent": map[string]any{
			"child": map[string]any{
				"key": 123,
			},
		},
		"top": 789,
	}, testMap2)
}

func TestEmptyPath(t *testing.T) {
	m := map[string]any{"": 1}
	for _, path := range [][]string{nil, {}} {
		assert.Nil(t, maps.Search(m, path))
		maps.Delete(m, path)
		assert.Equal(t, map[string]any{"": 1}, m)
	}

	// A single empty key is still a valid path.
	assert.Equal(t, 1, maps.Search(m, []string{""}))
	maps.Delete(m, []string{""})
	assert.Empty(t, m)
}

func TestSearch(t *testing.T) {
	assert.Equal(t, 123, maps.Search(testMap, []string{"parent", "child", "key"}))
	assert.Equal(t, map[string]any{
		"key":          123,
		"key.with.dot": 456,
	}, maps.Search(testMap, []string{"parent", "child"}))
	assert.Equal(t, 456, maps.Search(testMap, []string{"parent", "child", "key.with.dot"}))
	assert.Equal(t, 789, maps.Search(testMap, []string{"top"}))
	assert.Equal(t, map[string]any{}, maps.Search(testMap, []string{"empty"}))
	assert.Nil(t, maps.Search(testMap, []string{"xxx", "xxx"}))
}

func TestCopy(t *testing.T) {
	mp := map[string]any{
		"parent": map[string]any{
			"child": map[string]any{
				"key":          float64(123),
				"key.with.dot": float64(456),
			},
		},
		"top":   float64(789),
		"empty": map[string]any{},
	}
	assert.Equal(t, mp, maps.Copy(mp))
}

func TestLookupMaps(t *testing.T) {
	assert.Equal(t, map[string]bool{"a": true, "b": true}, maps.StringSliceToLookupMap([]string{"a", "b"}))
	assert.Equal(t, map[string]bool{}, maps.StringSliceToLookupMap(nil))
	assert.Equal(t, map[int64]bool{1: true, 2: true}, maps.Int64SliceToLookupMap([]int64{1, 2}))
	assert.Equal(t, map[int64]bool{}, maps.Int64SliceToLookupMap(nil))

}
