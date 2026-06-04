package service

import (
	"strings"
	"time"

	"github.com/syberalexis/id-manager/internal/apperr"
	"github.com/syberalexis/id-manager/internal/domain"
	"github.com/syberalexis/id-manager/internal/generation"
	"github.com/syberalexis/id-manager/internal/settings"
	"github.com/syberalexis/id-manager/internal/storage"
)

const maxAttempts = 10_000

// Association is an optional link to a person (only stored when the association setting is enabled).
type Association struct {
	FirstName string
	LastName  string
}

// ImportEntry is one record to import (e.g. from Active Directory).
type ImportEntry struct {
	Value     string
	FirstName string
	LastName  string
}

// ImportSummary reports the outcome of a bulk import.
type ImportSummary struct {
	Total    int `json:"total"`
	Imported int `json:"imported"`
	Skipped  int `json:"skipped"`
}

// IdentifierService generates, registers, lists, imports and deletes identifiers.
type IdentifierService struct {
	generator *generation.Generator
	repo      *storage.IdentifierRepository
	blocklist *BlocklistService
	settings  *settings.Service
	now       func() time.Time
}

func NewIdentifierService(
	generator *generation.Generator,
	repo *storage.IdentifierRepository,
	blocklist *BlocklistService,
	settings *settings.Service,
	now func() time.Time,
) *IdentifierService {
	return &IdentifierService{generator: generator, repo: repo, blocklist: blocklist, settings: settings, now: now}
}

// Generate produces a unique identifier from the spec and persists it. Collisions are handled by
// feeding the generator a growing set of values already known to clash. The unique constraint stays
// as a safety net against a concurrent insert.
func (s *IdentifierService) Generate(spec domain.GenerationSpec, assoc *Association) (*domain.Identifier, error) {
	excluded := make(map[string]struct{})
	for attempt := 0; attempt < maxAttempts; attempt++ {
		value, err := s.generator.Generate(spec, excluded)
		if err != nil {
			return nil, err
		}

		blocked := s.blocklist.IsBlocked(value)
		exists := false
		if !blocked {
			exists, err = s.repo.ExistsByValue(value)
			if err != nil {
				return nil, err
			}
		}
		if blocked || exists {
			excluded[value] = struct{}{}
			continue
		}

		id := &domain.Identifier{Value: value, Type: spec.Type(), CreatedAt: s.now()}
		if err := s.applyAssociation(id, assoc, spec); err != nil {
			return nil, err
		}
		created, err := s.repo.Insert(id)
		if err != nil {
			if e := apperr.As(err); e != nil && e.Kind == apperr.KindDuplicate {
				excluded[value] = struct{}{}
				continue
			}
			return nil, err
		}
		return created, nil
	}
	return nil, apperr.GenerationExhausted("could not generate a unique identifier after 10000 attempts")
}

// Add registers a pre-existing identifier value verbatim (e.g. a legacy id). The caller records how
// the value was originally produced via typ (patronymic, random or manual); AD is reserved for the
// import path.
func (s *IdentifierService) Add(value string, typ domain.IdentifierType, assoc *Association) (*domain.Identifier, error) {
	if s.blocklist.IsBlocked(value) {
		return nil, apperr.Blocked(value)
	}
	resolved, err := resolveManualType(typ)
	if err != nil {
		return nil, err
	}
	id := &domain.Identifier{Value: value, Type: resolved, CreatedAt: s.now()}
	if err := s.applyAssociation(id, assoc, nil); err != nil {
		return nil, err
	}
	return s.repo.Insert(id)
}

// resolveManualType defaults an empty type to MANUAL and rejects anything outside the set a human
// may declare when registering a value by hand.
func resolveManualType(typ domain.IdentifierType) (domain.IdentifierType, error) {
	switch typ {
	case "":
		return domain.Manual, nil
	case domain.NameBased, domain.RandomPattern, domain.Manual:
		return typ, nil
	default:
		return "", apperr.BadRequest("type must be NAME_BASED, RANDOM_PATTERN or MANUAL")
	}
}

// ResolveImportType defaults an empty type to AD and accepts any of the four identifier types.
func ResolveImportType(typ domain.IdentifierType) (domain.IdentifierType, error) {
	switch typ {
	case "":
		return domain.AD, nil
	case domain.AD, domain.Manual, domain.NameBased, domain.RandomPattern:
		return typ, nil
	default:
		return "", apperr.BadRequest("type must be AD, MANUAL, NAME_BASED or RANDOM_PATTERN")
	}
}

// Import inserts a batch of records (from AD), skipping blocked values and duplicates. Records are
// stored with the chosen type (default AD) and, when association is enabled, their first/last name.
func (s *IdentifierService) Import(entries []ImportEntry, typ domain.IdentifierType) (ImportSummary, error) {
	resolved, err := ResolveImportType(typ)
	if err != nil {
		return ImportSummary{}, err
	}
	enabled := s.settings.AssociationEnabled()
	sum := ImportSummary{Total: len(entries)}
	for _, e := range entries {
		value := strings.TrimSpace(e.Value)
		if value == "" || s.blocklist.IsBlocked(value) {
			sum.Skipped++
			continue
		}
		exists, err := s.repo.ExistsByValue(value)
		if err != nil {
			return sum, err
		}
		if exists {
			sum.Skipped++
			continue
		}
		id := &domain.Identifier{Value: value, Type: resolved, CreatedAt: s.now()}
		if enabled {
			setAssoc(id, e.FirstName, e.LastName)
		}
		if _, err := s.repo.Insert(id); err != nil {
			if ae := apperr.As(err); ae != nil && ae.Kind == apperr.KindDuplicate {
				sum.Skipped++
				continue
			}
			return sum, err
		}
		sum.Imported++
	}
	return sum, nil
}

func (s *IdentifierService) List() ([]domain.Identifier, error) { return s.repo.FindAll() }

func (s *IdentifierService) Get(id int64) (*domain.Identifier, error) { return s.repo.FindByID(id) }

func (s *IdentifierService) Delete(id int64) (bool, error) { return s.repo.DeleteByID(id) }

// applyAssociation stores the link when the setting is enabled, in which case both names are
// required. For a name-based spec the names default to the ones used for generation. When the
// setting is disabled the association is ignored.
func (s *IdentifierService) applyAssociation(id *domain.Identifier, assoc *Association, spec domain.GenerationSpec) error {
	if !s.settings.AssociationEnabled() {
		return nil
	}
	first, last := "", ""
	if assoc != nil {
		first, last = strings.TrimSpace(assoc.FirstName), strings.TrimSpace(assoc.LastName)
	}
	if first == "" || last == "" {
		if nb, ok := spec.(domain.NameBasedSpec); ok {
			first, last = strings.TrimSpace(nb.FirstName), strings.TrimSpace(nb.LastName)
		}
	}
	if first == "" || last == "" {
		return apperr.BadRequest("association is enabled: associated first and last name are required")
	}
	setAssoc(id, first, last)
	return nil
}

func setAssoc(id *domain.Identifier, first, last string) {
	first = strings.TrimSpace(first)
	last = strings.TrimSpace(last)
	if first != "" {
		id.AssociatedFirstName = &first
	}
	if last != "" {
		id.AssociatedLastName = &last
	}
}
