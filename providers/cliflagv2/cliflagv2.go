// Package cliflagv2 implements a koanf.Provider that reads commandline
// parameters as conf maps using urfave/cli/v2 flag.
package cliflagv2

import (
	"errors"
	"slices"
	"strings"

	"github.com/knadh/koanf/maps"
	"github.com/urfave/cli/v2"
)

// CliFlag implements a cli.Flag command line provider.
type CliFlag struct {
	ctx    *cli.Context
	delim  string
	config *Config
}

type Config struct {
	Defaults []string
}

// Provider returns a commandline flags provider that returns
// a nested map[string]any of environment variable where the
// nesting hierarchy of keys are defined by delim. For instance, the
// delim "." will convert the key `parent.child.key: 1`
// to `{parent: {child: {key: 1}}}`.
func Provider(f *cli.Context, delim string) *CliFlag {
	return &CliFlag{
		ctx:   f,
		delim: delim,
		config: &Config{
			Defaults: []string{},
		},
	}
}

// ProviderWithConfig returns a commandline flags provider with a
// Configuration struct attached.
func ProviderWithConfig(f *cli.Context, delim string, config *Config) *CliFlag {
	return &CliFlag{
		ctx:    f,
		delim:  delim,
		config: config,
	}

}

// ReadBytes is not supported by the cliflagv2 provider.
func (p *CliFlag) ReadBytes() ([]byte, error) {
	return nil, errors.New("cliflagv2 provider does not support this method")
}

// Read reads the flag variables and returns a nested conf map.
func (p *CliFlag) Read() (map[string]any, error) {
	out := make(map[string]any)

	// Get command lineage (from root to current command)
	lineage := p.ctx.Lineage()
	if len(lineage) > 0 {
		// Build command path and process flags for each level
		var cmdPath []string
		for i := len(lineage) - 1; i >= 0; i-- {
			cmd := lineage[i]
			if cmd.Command == nil {
				continue
			}
			cmdPath = append(cmdPath, cmd.Command.Name)
			prefix := strings.Join(cmdPath, p.delim)
			p.processFlags(cmd, prefix, out)
		}
	}

	if p.delim == "" {
		return out, nil
	}

	return maps.Unflatten(out, p.delim), nil
}

// processFlags reads flags through ctx, the context of the command that
// defines them. p.ctx is the innermost command, so reading there finds the
// child's flag when a parent and a child share a name.
func (p *CliFlag) processFlags(ctx *cli.Context, prefix string, out map[string]any) {
	for _, flag := range ctx.Command.Flags {
		name := flag.Names()[0]
		if !ctx.IsSet(name) && !slices.Contains(p.config.Defaults, name) {
			continue
		}

		if value := getFlagValue(ctx, flag, name); value != nil {
			// Build the full path for the flag.
			fullPath := name
			if prefix != "global" {
				fullPath = prefix + p.delim + name
			}
			p.setNestedValue(fullPath, value, out)
		}
	}
}

// setNestedValue sets a value in the nested configuration structure
func (p *CliFlag) setNestedValue(path string, value any, out map[string]any) {
	parts := strings.Split(path, p.delim)
	current := out

	// Navigate/create the nested structure
	for i := 0; i < len(parts)-1; i++ {
		if _, exists := current[parts[i]]; !exists {
			current[parts[i]] = make(map[string]any)
		}
		current = current[parts[i]].(map[string]any)
	}

	// Set the final value
	current[parts[len(parts)-1]] = value
}

// getFlagValue extracts the typed value of flag from ctx.
func getFlagValue(ctx *cli.Context, flag cli.Flag, name string) any {
	switch flag.(type) {
	case *cli.StringFlag:
		return ctx.String(name)
	case *cli.StringSliceFlag, *cli.MultiStringFlag:
		return ctx.StringSlice(name)
	case *cli.IntFlag:
		return ctx.Int(name)
	case *cli.Int64Flag:
		return ctx.Int64(name)
	case *cli.IntSliceFlag, *cli.MultiIntFlag:
		return ctx.IntSlice(name)
	case *cli.Int64SliceFlag, *cli.MultiInt64Flag:
		return ctx.Int64Slice(name)
	case *cli.UintFlag:
		return ctx.Uint(name)
	case *cli.Uint64Flag:
		return ctx.Uint64(name)
	case *cli.UintSliceFlag:
		return ctx.UintSlice(name)
	case *cli.Uint64SliceFlag:
		return ctx.Uint64Slice(name)
	case *cli.Float64Flag:
		return ctx.Float64(name)
	case *cli.Float64SliceFlag, *cli.MultiFloat64Flag:
		return ctx.Float64Slice(name)
	case *cli.BoolFlag:
		return ctx.Bool(name)
	case *cli.DurationFlag:
		return ctx.Duration(name)
	case *cli.TimestampFlag:
		return ctx.Timestamp(name)
	case *cli.PathFlag:
		return ctx.Path(name)
	default:
		return ctx.Generic(name)
	}
}
