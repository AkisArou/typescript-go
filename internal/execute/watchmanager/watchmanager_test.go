package watchmanager

import (
	"strconv"
	"testing"

	"github.com/microsoft/typescript-go/internal/tspath"
)

func TestDirectorySetCaseSensitive(t *testing.T) {
	t.Parallel()

	opts := tspath.ComparePathsOptions{UseCaseSensitiveFileNames: true}
	dirs := NewDirectorySet(map[string]bool{
		"/repo/src":   true,
		"/repo/types": false,
	}, opts)

	tests := []struct {
		path string
		want bool
	}{
		{path: "/repo/src", want: true},
		{path: "/repo/src/nested/deep", want: true},
		{path: "/repo/types", want: true},
		{path: "/repo/types/nested", want: false},
		{path: "/repo/other", want: false},
	}

	for _, test := range tests {
		if got := dirs.IsCovered(test.path); got != test.want {
			t.Errorf("DirectorySet.IsCovered(%q) = %v, want %v", test.path, got, test.want)
		}
	}
}

func TestDirectorySetCaseInsensitive(t *testing.T) {
	t.Parallel()

	opts := tspath.ComparePathsOptions{UseCaseSensitiveFileNames: false}
	dirs := NewDirectorySet(map[string]bool{"/repo/src": true}, opts)
	if !dirs.IsCovered("/REPO/SRC/nested") {
		t.Fatal("case-insensitive recursive ancestor should cover path")
	}
}

func TestDirectorySetPreservesOriginalPathAndUpgradesRecursive(t *testing.T) {
	t.Parallel()

	opts := tspath.ComparePathsOptions{UseCaseSensitiveFileNames: false}
	dirs := NewDirectorySet(nil, opts)
	dirs.Add("C:/Repo/Src", false)
	dirs.Add("c:/repo/src", true)

	got := dirs.Directories()
	if len(got) != 1 || !got["C:/Repo/Src"] {
		t.Fatalf("Directories() = %v, want original path with recursive=true", got)
	}
	if !dirs.IsCovered("C:/REPO/SRC/nested") {
		t.Fatal("upgraded recursive directory should cover case-variant descendant")
	}
}

func BenchmarkDirectorySetAdd(b *testing.B) {
	for _, useCaseSensitiveFileNames := range []bool{true, false} {
		caseName := "caseInsensitive"
		if useCaseSensitiveFileNames {
			caseName = "caseSensitive"
		}
		b.Run(caseName, func(b *testing.B) {
			for _, size := range []int{100, 1000, 5000} {
				paths := makeDirectorySetBenchmarkPaths(size)
				b.Run(strconv.Itoa(size), func(b *testing.B) {
					b.ReportAllocs()
					for b.Loop() {
						dirs := NewDirectorySet(nil, tspath.ComparePathsOptions{UseCaseSensitiveFileNames: useCaseSensitiveFileNames})
						for _, path := range paths {
							dirs.Add(path, false)
						}
					}
				})
			}
		})
	}
}

func BenchmarkDirectorySetIsCovered(b *testing.B) {
	for _, useCaseSensitiveFileNames := range []bool{true, false} {
		caseName := "caseInsensitive"
		if useCaseSensitiveFileNames {
			caseName = "caseSensitive"
		}
		b.Run(caseName, func(b *testing.B) {
			for _, size := range []int{100, 1000, 5000} {
				paths := makeDirectorySetBenchmarkPaths(size)
				dirs := NewDirectorySet(nil, tspath.ComparePathsOptions{UseCaseSensitiveFileNames: useCaseSensitiveFileNames})
				for _, path := range paths {
					dirs.Add(path, false)
				}
				b.Run(strconv.Itoa(size), func(b *testing.B) {
					b.ReportAllocs()
					for b.Loop() {
						for _, path := range paths {
							if !dirs.IsCovered(path) {
								b.Fatalf("expected %q to be covered", path)
							}
						}
					}
				})
			}
		})
	}
}

func makeDirectorySetBenchmarkPaths(size int) []string {
	paths := make([]string, size)
	for i := range size {
		paths[i] = "/repo/packages/package-" + strconv.Itoa(i) + "/src"
	}
	return paths
}
