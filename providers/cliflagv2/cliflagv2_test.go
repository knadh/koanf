package cliflagv2

import (
	"fmt"
	"os"
	"testing"

	"github.com/knadh/koanf/v2"
	"github.com/stretchr/testify/require"
	"github.com/urfave/cli/v2"
)

func TestCliFlag(t *testing.T) {
	cliApp := cli.App{
		Name: "testing",
		Action: func(ctx *cli.Context) error {
			p := Provider(ctx, ".")
			x, err := p.Read()
			require.NoError(t, err)
			require.NotEmpty(t, x)

			fmt.Printf("x: %v\n", x)

			k := koanf.New(".")
			err = k.Load(p, nil)

			fmt.Printf("k.All(): %v\n", k.All())

			return nil
		},
		Flags: []cli.Flag{
			cli.HelpFlag,
			cli.VersionFlag,
			&cli.StringFlag{
				Name:    "test",
				Usage:   "test flag",
				Value:   "test",
				Aliases: []string{"t"},
				EnvVars: []string{"TEST_FLAG"},
			},
		},
		Commands: []*cli.Command{
			{
				Name:        "x",
				Description: "yeah yeah testing",
				Action: func(ctx *cli.Context) error {
					p := Provider(ctx, ".")
					x, err := p.Read()
					require.NoError(t, err)
					require.NotEmpty(t, x)
					fmt.Printf("x: %s\n", x)

					k := koanf.New(".")
					err = k.Load(p, nil)

					fmt.Printf("k.All(): %v\n", k.All())

					require.Equal(t, k.String("testing.x.lol"), "dsf")
					return nil
				},
				Flags: []cli.Flag{
					cli.HelpFlag,
					cli.VersionFlag,
					&cli.StringFlag{
						Name:     "lol",
						Usage:    "test flag",
						Value:    "test",
						Required: true,
						EnvVars:  []string{"TEST_FLAG"},
					},
				},
			},
		},
	}

	x := append([]string{"testing", "--test", "gf", "x", "--lol", "dsf"}, os.Args...)
	err := cliApp.Run(append(x, os.Environ()...))
	require.NoError(t, err)
}

func TestCliFlagParentFlagsInSubcommand(t *testing.T) {
	run := func(t *testing.T, args []string) map[string]any {
		var all map[string]any
		cliApp := cli.App{
			Name: "app",
			Flags: []cli.Flag{
				&cli.StringFlag{Name: "mid"},
				&cli.StringFlag{Name: "name"},
			},
			Commands: []*cli.Command{
				{
					Name: "mid",
					Flags: []cli.Flag{
						&cli.StringFlag{Name: "region"},
						&cli.IntFlag{Name: "port"},
					},
					Subcommands: []*cli.Command{
						{
							Name: "leaf",
							Flags: []cli.Flag{
								&cli.StringFlag{Name: "name"},
							},
							Action: func(ctx *cli.Context) error {
								k := koanf.New(".")
								require.NoError(t, k.Load(Provider(ctx, "."), nil))
								all = k.All()
								return nil
							},
						},
					},
				},
			},
		}
		require.NoError(t, cliApp.Run(args))
		return all
	}

	t.Run("a middle command's flags are kept", func(t *testing.T) {
		all := run(t, []string{"app", "mid", "--region", "eu", "--port", "80", "leaf"})
		require.Equal(t, map[string]any{"app.mid.region": "eu", "app.mid.port": 80}, all)
	})

	t.Run("a parent and child sharing a name keep their own values", func(t *testing.T) {
		all := run(t, []string{"app", "--name", "root", "mid", "leaf", "--name", "child"})
		require.Equal(t, map[string]any{"app.name": "root", "app.mid.leaf.name": "child"}, all)
	})

	t.Run("a child's flag does not set the parent's key", func(t *testing.T) {
		all := run(t, []string{"app", "mid", "leaf", "--name", "child"})
		require.Equal(t, map[string]any{"app.mid.leaf.name": "child"}, all)
	})

	t.Run("a subcommand takes precedence over a flag with its name", func(t *testing.T) {
		all := run(t, []string{"app", "--mid", "parent", "mid", "--region", "child", "leaf"})
		require.Equal(t, map[string]any{"app.mid.region": "child"}, all)
	})
}

func TestCliFlagNativeValues(t *testing.T) {
	app := cli.App{
		Name: "app",
		Flags: []cli.Flag{
			&cli.UintFlag{Name: "count"},
			&cli.Uint64Flag{Name: "size"},
			&cli.UintSliceFlag{Name: "ports"},
			&cli.Uint64SliceFlag{Name: "ids"},
			&cli.Int64SliceFlag{Name: "offsets"},
			&cli.MultiStringFlag{Target: &cli.StringSliceFlag{Name: "tags"}},
			&cli.MultiIntFlag{Target: &cli.IntSliceFlag{Name: "ints"}},
			&cli.MultiInt64Flag{Target: &cli.Int64SliceFlag{Name: "longs"}},
			&cli.MultiFloat64Flag{Target: &cli.Float64SliceFlag{Name: "weights"}},
		},
		Action: func(ctx *cli.Context) error {
			got, err := Provider(ctx, ".").Read()
			require.NoError(t, err)
			require.Equal(t, map[string]any{
				"count": uint(2), "size": uint64(3),
				"ports": []uint{80}, "ids": []uint64{4}, "offsets": []int64{5},
				"tags": []string{"a", "b"}, "ints": []int{6}, "longs": []int64{7},
				"weights": []float64{1.5},
			}, got["app"])
			return nil
		},
	}
	require.NoError(t, app.Run([]string{"app", "--count", "2", "--size", "3",
		"--ports", "80", "--ids", "4", "--offsets", "5", "--tags", "a", "--tags", "b",
		"--ints", "6", "--longs", "7", "--weights", "1.5"}))
}
