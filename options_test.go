package main

import (
	"reflect"
	"strings"
	"testing"
)

func TestParseOptions(t *testing.T) {
	opts, err := parseOptions([]string{"--long", "-A", "--relations", "heads/topic"})
	if err != nil {
		t.Fatalf("parseOptions returned error: %v", err)
	}
	if !opts.Long || !opts.AllCommits || !opts.ShowRelations {
		t.Fatalf("expected long, all commits, and relations flags: %+v", opts)
	}
	if got, want := opts.Branches, []string{"heads/topic"}; !reflect.DeepEqual(got, want) {
		t.Fatalf("branches = %v, want %v", got, want)
	}
}

func TestParseOptionsUnknownLongFlag(t *testing.T) {
	_, err := parseOptions([]string{"--wat"})
	if err == nil {
		t.Fatal("expected unknown long flag to return an error")
	}
	if !strings.Contains(err.Error(), "--help") {
		t.Fatalf("error %q does not suggest --help", err)
	}
}

func TestParseOptionsCombinedShortFlags(t *testing.T) {
	opts, err := parseOptions([]string{"-lk"})
	if err != nil {
		t.Fatalf("parseOptions returned error: %v", err)
	}
	if !opts.Long || !opts.Key {
		t.Fatalf("expected long and key flags from -lk: %+v", opts)
	}
	if len(opts.Branches) != 0 {
		t.Fatalf("expected no branches, got %v", opts.Branches)
	}

	opts, err = parseOptions([]string{"-sra"})
	if err != nil {
		t.Fatalf("parseOptions returned error: %v", err)
	}
	if !opts.Short || !opts.ShowRelations || !opts.All {
		t.Fatalf("expected short, relations, and all flags from -sra: %+v", opts)
	}
}

func TestParseOptionsUnknownShortFlag(t *testing.T) {
	_, err := parseOptions([]string{"-z"})
	if err == nil {
		t.Fatal("expected unknown short flag to return an error")
	}
	if !strings.Contains(err.Error(), `"-z"`) {
		t.Fatalf("error %q does not mention -z", err)
	}
	if !strings.Contains(err.Error(), "--help") {
		t.Fatalf("error %q does not suggest --help", err)
	}

	if _, err := parseOptions([]string{"-lz"}); err == nil {
		t.Fatal("expected unknown short flag inside a group to return an error")
	}
}

func TestParseOptionsInterspersedFlagsAndBranches(t *testing.T) {
	opts, err := parseOptions([]string{"-l", "heads/topic", "-A", "feature/x", "--relations"})
	if err != nil {
		t.Fatalf("parseOptions returned error: %v", err)
	}
	if !opts.Long || !opts.AllCommits || !opts.ShowRelations {
		t.Fatalf("expected flags to be set across positional args: %+v", opts)
	}
	if got, want := opts.Branches, []string{"heads/topic", "feature/x"}; !reflect.DeepEqual(got, want) {
		t.Fatalf("branches = %v, want %v", got, want)
	}
}

func TestParseOptionsEndOfOptionsMarker(t *testing.T) {
	opts, err := parseOptions([]string{"-l", "--", "-not-a-flag", "--also-not"})
	if err != nil {
		t.Fatalf("parseOptions returned error: %v", err)
	}
	if !opts.Long {
		t.Fatalf("expected long flag set: %+v", opts)
	}
	if got, want := opts.Branches, []string{"-not-a-flag", "--also-not"}; !reflect.DeepEqual(got, want) {
		t.Fatalf("branches = %v, want %v", got, want)
	}
}

func TestParseOptionsVersionIsLongOnly(t *testing.T) {
	if _, err := parseOptions([]string{"-version"}); err == nil {
		t.Fatal("expected -version to be parsed as a short-flag group and fail")
	}

	opts, err := parseOptions([]string{"--version"})
	if err != nil {
		t.Fatalf("parseOptions returned error: %v", err)
	}
	if !opts.Version {
		t.Fatalf("expected --version to set Version: %+v", opts)
	}
}

func TestParseOptionsBareDashIsRejected(t *testing.T) {
	if _, err := parseOptions([]string{"-"}); err == nil {
		t.Fatal("expected bare - to return an error")
	}
}
