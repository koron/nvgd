package file

import (
	"bytes"
	"fmt"
	"io"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/koron/nvgd/internal/assert"
)

func TestBzip2(t *testing.T) {
	r, stripped, err := fileOpen("testdata/file_test.bz2", false)
	if err != nil {
		t.Fatal(err)
	}
	defer r.Close()
	b, err := io.ReadAll(r)
	if err != nil {
		t.Fatal(err)
	}
	s := (string)(b)
	if s != "this is bz2 compressed" {
		t.Errorf("content of \"testdata/file_test.bz2\" is unexpected: %q", s)
	}
	assert.Equal(t, "testdata/file_test", stripped, "unmatch stripped")
}

func TestBzip2KeepCompress(t *testing.T) {
	r, stripped, err := fileOpen("testdata/file_test.bz2", true)
	if err != nil {
		t.Fatal(err)
	}
	defer r.Close()
	got, err := io.ReadAll(r)
	if err != nil {
		t.Fatal(err)
	}

	want, err := os.ReadFile("testdata/file_test.bz2")
	if err != nil {
		t.Fatal(err)
	}

	assert.Equal(t, want, got, "")

	assert.Equal(t, "testdata/file_test.bz2", stripped, "should not stripped")
}

func TestGzip(t *testing.T) {
	r, stripped, err := fileOpen("testdata/file_test.gz", false)
	if err != nil {
		t.Fatal(err)
	}
	defer r.Close()
	b, err := io.ReadAll(r)
	if err != nil {
		t.Fatal(err)
	}
	s := (string)(b)
	if s != "this is gzip compressed" {
		t.Errorf("content of \"testdata/file_test.gz\" is unexpected: %q", s)
	}
	assert.Equal(t, "testdata/file_test", stripped, "unmatch stripped")
}

func TestLZ4(t *testing.T) {
	r, stripped, err := fileOpen("testdata/file_test.lz4", false)
	if err != nil {
		t.Fatal(err)
	}
	defer r.Close()
	b, err := io.ReadAll(r)
	if err != nil {
		t.Fatal(err)
	}
	s := (string)(b)
	if s != "this is lz4 compressed" {
		t.Errorf("content of \"testdata/file_test.lz4\" is unexpected: %q", s)
	}
	assert.Equal(t, "testdata/file_test", stripped, "unmatch stripped")
}

func TestMatch(t *testing.T) {
	sep := string(filepath.Separator)
	cases := []struct {
		path string
		base []string
		want bool
	}{
		{"/allowed/ok.txt", []string{"/allowed"}, true},
		{"/allowed", []string{"/allowed"}, true},
		{"/allowed/", []string{"/allowed"}, true},
		{"/allowed/ok.txt", []string{"/allowed/"}, true},
		{"/allowed/../outside.txt", []string{"/allowed"}, false},
		{"/allowed/./ok.txt", []string{"/allowed"}, true},
		{"/allowed//ok.txt", []string{"/allowed"}, true},
		{"/allowed-secret/key.txt", []string{"/allowed"}, false},
		{"/allowed/ok.txt", []string{"/other"}, false},
		{"/anything", []string{sep}, true},
		{"/allowed/ok.txt", []string{"/allowed/../allowed"}, true},
		{"/allowed/ok.txt", nil, true}, // empty list handled by caller via defaultValue
	}
	for _, c := range cases {
		if got := match(c.path, c.base, true); got != c.want {
			t.Errorf("match(%q, %v) = %v, want %v", c.path, c.base, got, c.want)
		}
	}
	// Empty list returns defaultValue.
	if match("/x", nil, false) {
		t.Errorf("match with empty list should return defaultValue false")
	}
}

func TestIsAccessible(t *testing.T) {
	fc := FileConfig{
		Locations:  []string{"/allowed"},
		Forbiddens: []string{"/allowed/forbidden.txt"},
	}
	cases := []struct {
		path string
		want bool
	}{
		{"/allowed/ok.txt", true},
		{"/allowed/forbidden.txt", false},
		{"/allowed/./forbidden.txt", false},
		{"/allowed/../outside.txt", false},
		{"/allowed-secret/key.txt", false},
		{"/outside.txt", false},
	}
	for _, c := range cases {
		if got := fc.isAccessible(c.path); got != c.want {
			t.Errorf("isAccessible(%q) = %v, want %v", c.path, got, c.want)
		}
	}
	// No restrictions: everything accessible.
	var open FileConfig
	if !open.isAccessible("/anywhere/at/all") {
		t.Errorf("empty config should allow all paths")
	}
}

func TestActualOpenGlobNoMatch(t *testing.T) {
	f := &File{}
	_, err := f.actualOpen(&url.URL{Path: "testdata/nonexistent*"}, false)
	if err == nil {
		t.Fatal("expected error for glob with no matches")
	}
	if !strings.HasPrefix(err.Error(), "no matches:") {
		t.Errorf("expected 'no matches:' error, got: %v", err)
	}
}

type errReader struct {
	io.Reader
}

func (r *errReader) Close() error {
	return fmt.Errorf("close error")
}

func TestMultiRCCollectsErrors(t *testing.T) {
	r1 := struct {
		io.Reader
		io.Closer
	}{bytes.NewReader([]byte("a")), io.NopCloser(nil)}
	r2 := &errReader{Reader: bytes.NewReader([]byte("b"))}
	mrc := newMultiRC(r1, r2)
	err := mrc.Close()
	if err == nil {
		t.Fatal("expected error from multiRC.Close()")
	}
	if !strings.Contains(err.Error(), "close error") {
		t.Errorf("expected 'close error' in: %v", err)
	}
}

func TestMultiRC(t *testing.T) {
	f := &File{}
	r, err := f.openMulti([]string{
		"testdata/file_test.bz2",
		"testdata/file_test.gz",
		"testdata/file_test.lz4",
	}, "testdata/;file_test.*", false)
	if err != nil {
		t.Fatal(err)
	}
	defer r.Close()
	b, err := io.ReadAll(r)
	if err != nil {
		t.Fatal(err)
	}
	s := string(b)
	if s != `this is bz2 compressedthis is gzip compressedthis is lz4 compressed` {
		t.Errorf("multi RC failed: %q", s)
	}
}
