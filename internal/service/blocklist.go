package service

import (
	"regexp"
	"sync"
	"time"

	"github.com/syberalexis/id-manager/internal/apperr"
	"github.com/syberalexis/id-manager/internal/domain"
	"github.com/syberalexis/id-manager/internal/storage"
)

// BlocklistService is the global exclusion list of regexes. A value is blocked if any pattern is
// found anywhere in it (case-insensitive), so "sex" blocks "sex666", while "^sex666$" blocks only
// that exact value. Compiled patterns are cached in memory and reloaded whenever the list changes.
type BlocklistService struct {
	repo     *storage.BlockedPatternRepository
	mu       sync.RWMutex
	compiled []*regexp.Regexp
}

func NewBlocklistService(repo *storage.BlockedPatternRepository) (*BlocklistService, error) {
	s := &BlocklistService{repo: repo}
	if err := s.Reload(); err != nil {
		return nil, err
	}
	return s, nil
}

func (s *BlocklistService) IsBlocked(value string) bool {
	s.mu.RLock()
	defer s.mu.RUnlock()
	for _, p := range s.compiled {
		if p.MatchString(value) {
			return true
		}
	}
	return false
}

func (s *BlocklistService) List() ([]domain.BlockedPattern, error) {
	return s.repo.FindAll()
}

func (s *BlocklistService) Add(pattern string) (*domain.BlockedPattern, error) {
	if _, err := compile(pattern); err != nil { // validate before persisting
		return nil, err
	}
	saved, err := s.repo.Insert(&domain.BlockedPattern{Pattern: pattern, CreatedAt: time.Now()})
	if err != nil {
		return nil, err
	}
	if err := s.Reload(); err != nil {
		return nil, err
	}
	return saved, nil
}

func (s *BlocklistService) Remove(id int64) (bool, error) {
	removed, err := s.repo.DeleteByID(id)
	if err != nil {
		return false, err
	}
	if removed {
		if err := s.Reload(); err != nil {
			return false, err
		}
	}
	return removed, nil
}

func (s *BlocklistService) Reload() error {
	patterns, err := s.repo.FindAll()
	if err != nil {
		return err
	}
	compiled := make([]*regexp.Regexp, 0, len(patterns))
	for _, p := range patterns {
		re, err := compile(p.Pattern)
		if err != nil {
			return err
		}
		compiled = append(compiled, re)
	}
	s.mu.Lock()
	s.compiled = compiled
	s.mu.Unlock()
	return nil
}

func compile(regex string) (*regexp.Regexp, error) {
	re, err := regexp.Compile("(?i)" + regex)
	if err != nil {
		return nil, apperr.BadRequest("invalid exclusion regex: " + err.Error())
	}
	return re, nil
}
