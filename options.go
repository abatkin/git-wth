package main

import (
	"fmt"
	"strings"
)

type Options struct {
	Help          bool
	Long          bool
	Short         bool
	All           bool
	AllCommits    bool
	DumpConfig    bool
	Key           bool
	ShowRelations bool
	Version       bool
	Branches      []string
}

func parseOptions(args []string) (Options, error) {
	var opts Options
	endOfOptions := false
	for _, arg := range args {
		if endOfOptions {
			opts.Branches = append(opts.Branches, arg)
			continue
		}
		switch {
		case arg == "--":
			endOfOptions = true
		case strings.HasPrefix(arg, "--"):
			if err := applyLongFlag(&opts, arg); err != nil {
				return opts, err
			}
		case strings.HasPrefix(arg, "-") && len(arg) > 1:
			if err := applyShortFlags(&opts, arg); err != nil {
				return opts, err
			}
		case arg == "-":
			return opts, unknownFlagError(arg)
		default:
			opts.Branches = append(opts.Branches, arg)
		}
	}
	return opts, nil
}

func applyLongFlag(opts *Options, arg string) error {
	switch arg {
	case "--help":
		opts.Help = true
	case "--long":
		opts.Long = true
	case "--short":
		opts.Short = true
	case "--all":
		opts.All = true
	case "--all-commits":
		opts.AllCommits = true
	case "--dump-config":
		opts.DumpConfig = true
	case "--key":
		opts.Key = true
	case "--relations":
		opts.ShowRelations = true
	case "--version":
		opts.Version = true
	default:
		return unknownFlagError(arg)
	}
	return nil
}

func applyShortFlags(opts *Options, arg string) error {
	for _, r := range arg[1:] {
		switch r {
		case 'h':
			opts.Help = true
		case 'l':
			opts.Long = true
		case 's':
			opts.Short = true
		case 'a':
			opts.All = true
		case 'A':
			opts.AllCommits = true
		case 'k':
			opts.Key = true
		case 'r':
			opts.ShowRelations = true
		default:
			return unknownFlagError("-" + string(r))
		}
	}
	return nil
}

func unknownFlagError(flag string) error {
	return fmt.Errorf("Error: unknown flag %q. See --help for usage.", flag)
}
