// 读取 .gitignore 文件，过滤掉不需要处理的文件

package utils

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"

	"github.com/go-git/go-git/v5/plumbing/format/gitignore"
)

type gitignoreMatcherStore struct {
	matchers sync.Map
}

var globalMatcherStore = &gitignoreMatcherStore{}

func (s *gitignoreMatcherStore) loadMatcherForRepo(repoPath string) (gitignore.Matcher, error) {
	// 使用 repoPath 的绝对路径作为键，检查是否已经加载过
	absRepoPath, err := filepath.Abs(repoPath)
	if err != nil {
		return nil, fmt.Errorf("failed to get absolute path for repo: %v", err)
	}
	// 优先从缓存中读取 Matcher
	if matcher, ok := s.matchers.Load(absRepoPath); ok {
		return matcher.(gitignore.Matcher), nil
	}
	// 如果缓存中不存在，则需要加载 .gitignore 文件
	gitignoreFilePath := filepath.Join(absRepoPath, ".gitignore")
	if _, err := os.Stat(gitignoreFilePath); os.IsNotExist(err) {
		// 如果 .gitignore 文件不存在，返回一个空的 Matcher
		emptyMatcher := gitignore.NewMatcher(nil)
		s.matchers.Store(absRepoPath, emptyMatcher)
		return emptyMatcher, nil
	} else if err != nil {
		return nil, fmt.Errorf("failed to stat .gitignore file at %s: %v", gitignoreFilePath, err)
	}

	// 读取 .gitignore 文件内容
	content, err := os.ReadFile(gitignoreFilePath)
	if err != nil {
		return nil, fmt.Errorf("failed to read .gitignore file at %s: %v", gitignoreFilePath, err)
	}

	var patterns []gitignore.Pattern
	for _, line := range strings.Split(string(content), "\n") {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		patterns = append(patterns, gitignore.ParsePattern(line, nil))
	}

	matcher := gitignore.NewMatcher(patterns)
	s.matchers.Store(absRepoPath, matcher)

	return matcher, nil
}

func IsIgnored(repoPath string, filePath string) (bool, error) {
	matcher, err := globalMatcherStore.loadMatcherForRepo(repoPath)
	if err != nil {
		return false, err
	}

	absRepoPath, err := filepath.Abs(repoPath)
	if err != nil {
		return false, fmt.Errorf("failed to get absolute path for repo: %v", err)
	}

	absFilePath, err := filepath.Abs(filePath)
	if err != nil {
		return false, fmt.Errorf("failed to get absolute path for file: %v", err)
	}

	// 计算相对于仓库根目录的路径
	relPath, err := filepath.Rel(absRepoPath, absFilePath)
	if err != nil {
		return false, fmt.Errorf("failed to get relative path: %v", err)
	}

	pathComponents := strings.Split(relPath, string(os.PathSeparator))
	// 判断 filePath 是文件还是目录
	fileInfo, statErr := os.Stat(absFilePath)
	isDir := false
	if statErr == nil {
		isDir = fileInfo.IsDir()
	} else if os.IsNotExist(statErr) {

		if strings.HasSuffix(filePath, string(os.PathSeparator)) {
			isDir = true
		}

	} else {
		return false, fmt.Errorf("failed to stat target path '%s': %w", filePath, statErr)
	}

	return matcher.Match(pathComponents, isDir), nil
}
