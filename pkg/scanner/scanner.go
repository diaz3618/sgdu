package scanner

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"sync"
	"sync/atomic"
)

type FileInfo struct {
	Path      string
	Name      string
	Size      int64
	IsDir     bool
	FileCount int64
	Children  []*FileInfo
}

type ScanOptions struct {
	MaxDepth   int
	Parallel   bool
	MaxWorkers int
}

type Scanner struct {
	options    ScanOptions
	totalFiles atomic.Int64
	totalDirs  atomic.Int64
	totalBytes atomic.Int64
	errors     []error
	errorsMu   sync.Mutex
}

func NewScanner(opts ScanOptions) *Scanner {
	if opts.MaxWorkers <= 0 {
		opts.MaxWorkers = 4
	}
	return &Scanner{
		options: opts,
		errors:  make([]error, 0),
	}
}

func (s *Scanner) ScanDirectory(path string) (*FileInfo, error) {
	absPath, err := filepath.Abs(path)
	if err != nil {
		return nil, fmt.Errorf("failed to resolve path: %w", err)
	}

	stat, err := os.Lstat(absPath)
	if err != nil {
		return nil, fmt.Errorf("failed to stat path: %w", err)
	}

	if !stat.IsDir() {
		return &FileInfo{
			Path:  absPath,
			Name:  filepath.Base(absPath),
			Size:  stat.Size(),
			IsDir: false,
		}, nil
	}

	root := &FileInfo{
		Path:     absPath,
		Name:     filepath.Base(absPath),
		IsDir:    true,
		Children: make([]*FileInfo, 0),
	}

	if s.options.Parallel {
		s.scanParallel(root, 0)
	} else {
		s.scanSequential(root, 0)
	}

	return root, nil
}

func (s *Scanner) scanSequential(dir *FileInfo, depth int) {
	if s.options.MaxDepth > 0 && depth >= s.options.MaxDepth {
		return
	}

	entries, err := os.ReadDir(dir.Path)
	if err != nil {
		s.addError(fmt.Errorf("failed to read %s: %w", dir.Path, err))
		return
	}

	for _, entry := range entries {
		fullPath := filepath.Join(dir.Path, entry.Name())
		info, err := entry.Info()
		if err != nil {
			s.addError(fmt.Errorf("failed to stat %s: %w", fullPath, err))
			continue
		}

		fileInfo := &FileInfo{
			Path:  fullPath,
			Name:  entry.Name(),
			IsDir: entry.IsDir(),
		}

		if entry.IsDir() {
			s.totalDirs.Add(1)
			fileInfo.Children = make([]*FileInfo, 0)
			s.scanSequential(fileInfo, depth+1)
			dir.FileCount += fileInfo.FileCount
		} else {
			fileInfo.Size = info.Size()
			s.totalFiles.Add(1)
			s.totalBytes.Add(info.Size())
			dir.FileCount++
		}

		dir.Size += fileInfo.Size
		dir.Children = append(dir.Children, fileInfo)
	}
}

func (s *Scanner) scanParallel(dir *FileInfo, depth int) {
	if s.options.MaxDepth > 0 && depth >= s.options.MaxDepth {
		return
	}

	entries, err := os.ReadDir(dir.Path)
	if err != nil {
		s.addError(fmt.Errorf("failed to read %s: %w", dir.Path, err))
		return
	}

	var wg sync.WaitGroup
	var mu sync.Mutex
	sem := make(chan struct{}, s.options.MaxWorkers)

	for _, entry := range entries {
		entry := entry
		fullPath := filepath.Join(dir.Path, entry.Name())

		info, err := entry.Info()
		if err != nil {
			s.addError(fmt.Errorf("failed to stat %s: %w", fullPath, err))
			continue
		}

		fileInfo := &FileInfo{
			Path:  fullPath,
			Name:  entry.Name(),
			IsDir: entry.IsDir(),
		}

		if entry.IsDir() {
			s.totalDirs.Add(1)
			fileInfo.Children = make([]*FileInfo, 0)

			wg.Add(1)
			go func(fi *FileInfo) {
				defer wg.Done()
				sem <- struct{}{}
				defer func() { <-sem }()

				s.scanSequential(fi, depth+1)

				mu.Lock()
				dir.FileCount += fi.FileCount
				dir.Size += fi.Size
				dir.Children = append(dir.Children, fi)
				mu.Unlock()
			}(fileInfo)
		} else {
			fileInfo.Size = info.Size()
			s.totalFiles.Add(1)
			s.totalBytes.Add(info.Size())

			mu.Lock()
			dir.FileCount++
			dir.Size += fileInfo.Size
			dir.Children = append(dir.Children, fileInfo)
			mu.Unlock()
		}
	}

	wg.Wait()
}

func (s *Scanner) addError(err error) {
	s.errorsMu.Lock()
	defer s.errorsMu.Unlock()
	s.errors = append(s.errors, err)
}

func (s *Scanner) GetStats() (files, dirs, bytes int64) {
	return s.totalFiles.Load(), s.totalDirs.Load(), s.totalBytes.Load()
}

func (s *Scanner) GetErrors() []error {
	s.errorsMu.Lock()
	defer s.errorsMu.Unlock()
	return append([]error{}, s.errors...)
}

func GetLargestDirectories(root *FileInfo, n int) []*FileInfo {
	if root == nil {
		return nil
	}

	var dirs []*FileInfo
	collectDirs(root, &dirs)

	sort.Slice(dirs, func(i, j int) bool {
		return dirs[i].Size > dirs[j].Size
	})

	if n > 0 && n < len(dirs) {
		return dirs[:n]
	}
	return dirs
}

func GetLargestFiles(root *FileInfo, n int) []*FileInfo {
	if root == nil {
		return nil
	}

	var files []*FileInfo
	collectFiles(root, &files)

	sort.Slice(files, func(i, j int) bool {
		return files[i].Size > files[j].Size
	})

	if n > 0 && n < len(files) {
		return files[:n]
	}
	return files
}

func collectDirs(fi *FileInfo, dirs *[]*FileInfo) {
	if fi.IsDir {
		*dirs = append(*dirs, fi)
	}
	for _, child := range fi.Children {
		collectDirs(child, dirs)
	}
}

func collectFiles(fi *FileInfo, files *[]*FileInfo) {
	if !fi.IsDir {
		*files = append(*files, fi)
	}
	for _, child := range fi.Children {
		collectFiles(child, files)
	}
}

func WalkTree(root *FileInfo, depth int, fn func(*FileInfo, int)) {
	if root == nil {
		return
	}

	fn(root, depth)
	for _, child := range root.Children {
		WalkTree(child, depth+1, fn)
	}
}
