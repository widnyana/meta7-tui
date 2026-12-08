package discover

import (
	"bufio"
	"errors"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

type Bucket string

const (
	BucketActive   Bucket = "impl"
	BucketDone     Bucket = "done"
	BucketImplDone Bucket = "impl_done"
	BucketArchive  Bucket = "archive"
)

const (
	implSuffix  = ".impl"
	stateSuffix = ".state.graph"
)

var ErrNoHarness = errors.New("no .harness directory found")

type Root struct {
	Harness string
	Impl    string
}

type Entry struct {
	Stem   string
	Bucket Bucket
	Impl   string
	State  string
}

func (e Entry) Paired() bool { return e.Impl != "" && e.State != "" }

func FindRoot(start string) (Root, error) {
	dir, err := filepath.Abs(start)
	if err != nil {
		return Root{}, err
	}
	for {
		candidate := filepath.Join(dir, ".harness")
		if info, statErr := os.Stat(candidate); statErr == nil && info.IsDir() {
			return Root{Harness: candidate, Impl: implRoot(candidate, dir)}, nil
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			return Root{}, ErrNoHarness
		}
		dir = parent
	}
}

func implRoot(harness, repo string) string {
	fallback := filepath.Join(harness, "impl")
	file, err := os.Open(filepath.Join(harness, "meta7.yaml"))
	if err != nil {
		return fallback
	}
	defer func() { _ = file.Close() }()
	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		value, ok := strings.CutPrefix(line, "impl:")
		if !ok {
			continue
		}
		if i := strings.Index(value, "#"); i >= 0 {
			value = value[:i]
		}
		value = strings.Trim(strings.TrimSpace(value), `"'`)
		if value == "" {
			return fallback
		}
		if filepath.IsAbs(value) {
			return value
		}
		return filepath.Join(repo, value)
	}
	return fallback
}

func Entries(root Root) ([]Entry, error) {
	buckets := []struct {
		name Bucket
		dir  string
	}{
		{BucketActive, root.Impl},
		{BucketDone, filepath.Join(root.Harness, "done")},
		{BucketImplDone, filepath.Join(root.Harness, "impl_done")},
		{BucketArchive, filepath.Join(root.Harness, "archive")},
	}
	var all []Entry
	for _, b := range buckets {
		found, err := scanBucket(b.name, b.dir)
		if err != nil {
			return nil, err
		}
		all = append(all, found...)
	}
	sort.SliceStable(all, func(i, j int) bool {
		if all[i].Bucket != all[j].Bucket {
			return bucketRank(all[i].Bucket) < bucketRank(all[j].Bucket)
		}
		return naturalLess(all[i].Stem, all[j].Stem)
	})
	return all, nil
}

func bucketRank(b Bucket) int {
	switch b {
	case BucketActive:
		return 0
	case BucketDone:
		return 1
	case BucketImplDone:
		return 2
	default:
		return 3
	}
}

func scanBucket(bucket Bucket, dir string) ([]Entry, error) {
	items, err := os.ReadDir(dir)
	if errors.Is(err, os.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	byStem := map[string]*Entry{}
	for _, item := range items {
		if item.IsDir() {
			continue
		}
		name := item.Name()
		path := filepath.Join(dir, name)
		var stem string
		var isImpl bool
		switch {
		case strings.HasSuffix(name, stateSuffix):
			stem = strings.TrimSuffix(name, stateSuffix)
		case strings.HasSuffix(name, implSuffix):
			stem = strings.TrimSuffix(name, implSuffix)
			isImpl = true
		default:
			continue
		}
		stem = strings.TrimPrefix(stem, ".")
		entry := byStem[stem]
		if entry == nil {
			entry = &Entry{Stem: stem, Bucket: bucket}
			byStem[stem] = entry
		}
		if isImpl {
			entry.Impl = path
		} else {
			entry.State = path
		}
	}
	out := make([]Entry, 0, len(byStem))
	for _, e := range byStem {
		out = append(out, *e)
	}
	return out, nil
}

func naturalLess(a, b string) bool {
	an, aok := leadingNumber(a)
	bn, bok := leadingNumber(b)
	if aok && bok && an != bn {
		return an < bn
	}
	if aok != bok {
		return aok
	}
	return a < b
}

func leadingNumber(s string) (int, bool) {
	n, i := 0, 0
	for i < len(s) && s[i] >= '0' && s[i] <= '9' {
		n = n*10 + int(s[i]-'0')
		i++
	}
	return n, i > 0
}
