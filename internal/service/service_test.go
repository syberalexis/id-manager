package service

import (
	"testing"
	"time"

	"github.com/glebarez/sqlite"
	"github.com/syberalexis/id-manager/internal/apperr"
	"github.com/syberalexis/id-manager/internal/domain"
	"github.com/syberalexis/id-manager/internal/generation"
	"github.com/syberalexis/id-manager/internal/secret"
	"github.com/syberalexis/id-manager/internal/settings"
	"github.com/syberalexis/id-manager/internal/storage"
	"gorm.io/gorm"
)

func newTestDB(t *testing.T) *gorm.DB {
	t.Helper()
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{TranslateError: true})
	if err != nil {
		t.Fatal(err)
	}
	if err := db.AutoMigrate(
		&domain.Identifier{}, &domain.BlockedPattern{}, &domain.Setting{},
		&domain.User{}, &domain.APIToken{},
	); err != nil {
		t.Fatal(err)
	}
	return db
}

func newServices(t *testing.T) (*IdentifierService, *BlocklistService, *settings.Service) {
	t.Helper()
	db := newTestDB(t)
	idRepo := storage.NewIdentifierRepository(db)
	blockRepo := storage.NewBlockedPatternRepository(db)
	blocklist, err := NewBlocklistService(blockRepo)
	if err != nil {
		t.Fatal(err)
	}
	cipher, err := secret.New([]byte("test-encryption-key"))
	if err != nil {
		t.Fatal(err)
	}
	settingsSvc, err := settings.New(storage.NewSettingRepository(db), cipher)
	if err != nil {
		t.Fatal(err)
	}
	gen := generation.NewGenerator(generation.NewPatternRenderer(deterministicSource()))
	fixed := func() time.Time { return time.Unix(0, 0).UTC() }
	return NewIdentifierService(gen, idRepo, blocklist, settingsSvc, fixed), blocklist, settingsSvc
}

func TestGenerateNameBasedPersistsAndDeduplicates(t *testing.T) {
	svc, _, _ := newServices(t)
	spec := domain.NameBasedSpec{FirstName: "jean", LastName: "dupont", Pattern: `\1{3}\2{3}`}

	first, err := svc.Generate(spec, nil)
	if err != nil || first.Value != "jeadup" {
		t.Fatalf("first = %v (err=%v), want jeadup", first, err)
	}
	second, err := svc.Generate(spec, nil)
	if err != nil || second.Value != "jeaduo" {
		t.Fatalf("second = %v (err=%v), want jeaduo (next combination)", second, err)
	}
}

func TestAssociationStoredOnlyWhenEnabled(t *testing.T) {
	svc, _, set := newServices(t)
	spec := domain.NameBasedSpec{FirstName: "Jean", LastName: "Dupont", Pattern: `\1{3}\2{3}`}

	// disabled by default → no association even with names
	off, _ := svc.Generate(spec, nil)
	if off.AssociatedFirstName != nil || off.AssociatedLastName != nil {
		t.Fatalf("expected no association when disabled, got %v/%v", off.AssociatedFirstName, off.AssociatedLastName)
	}

	if err := set.Set(domain.SettingAssociationEnabled, "true"); err != nil {
		t.Fatal(err)
	}
	on, _ := svc.Add("legacy99", domain.NameBased, &Association{FirstName: "Marie", LastName: "Martin"})
	if on.AssociatedFirstName == nil || *on.AssociatedFirstName != "Marie" {
		t.Fatalf("expected association Marie, got %v", on.AssociatedFirstName)
	}
}

func TestAddRejectsDuplicate(t *testing.T) {
	svc, _, _ := newServices(t)
	if _, err := svc.Add("legacy01", domain.Manual, nil); err != nil {
		t.Fatal(err)
	}
	_, err := svc.Add("legacy01", domain.Manual, nil)
	if e := apperr.As(err); e == nil || e.Kind != apperr.KindDuplicate {
		t.Errorf("want duplicate error, got %v", err)
	}
}

func TestAddRejectsBlockedValue(t *testing.T) {
	svc, blocklist, _ := newServices(t)
	if _, err := blocklist.Add("sex"); err != nil {
		t.Fatal(err)
	}
	_, err := svc.Add("sex666", domain.Manual, nil)
	if e := apperr.As(err); e == nil || e.Kind != apperr.KindBlocked {
		t.Errorf("want blocked error, got %v", err)
	}
}

func TestAssociationRequiredWhenEnabled(t *testing.T) {
	svc, _, set := newServices(t)
	if err := set.Set(domain.SettingAssociationEnabled, "true"); err != nil {
		t.Fatal(err)
	}

	// manual add without names is rejected
	if _, err := svc.Add("legacy-x", domain.Manual, nil); apperr.As(err) == nil || apperr.As(err).Kind != apperr.KindBadRequest {
		t.Errorf("want bad_request for missing association, got %v", err)
	}
	// random generation without names is rejected
	_, err := svc.Generate(domain.PatternSpec{Pattern: `[a-z]{3}`}, nil)
	if apperr.As(err) == nil || apperr.As(err).Kind != apperr.KindBadRequest {
		t.Errorf("want bad_request for missing association on random, got %v", err)
	}
	// name-based generation derives the association from the generation names
	created, err := svc.Generate(domain.NameBasedSpec{FirstName: "Jean", LastName: "Dupont", Pattern: `\1{3}\2{3}`}, nil)
	if err != nil || created.AssociatedLastName == nil || *created.AssociatedLastName != "Dupont" {
		t.Errorf("expected derived association, got %v (err=%v)", created, err)
	}
}

func TestAddStoresChosenTypeAndRejectsInvalid(t *testing.T) {
	svc, _, _ := newServices(t)

	created, err := svc.Add("legacy-pat", domain.NameBased, nil)
	if err != nil || created.Type != domain.NameBased {
		t.Fatalf("got %v (err=%v), want type NAME_BASED", created, err)
	}

	// empty type defaults to MANUAL
	def, _ := svc.Add("legacy-def", "", nil)
	if def.Type != domain.Manual {
		t.Errorf("empty type = %s, want MANUAL", def.Type)
	}

	// AD is reserved for the import path and rejected here
	_, err = svc.Add("legacy-ad", domain.AD, nil)
	if e := apperr.As(err); e == nil || e.Kind != apperr.KindBadRequest {
		t.Errorf("want bad_request for AD type, got %v", err)
	}
}

func TestBlocklistIsCaseInsensitiveFind(t *testing.T) {
	_, blocklist, _ := newServices(t)
	if _, err := blocklist.Add("sex"); err != nil {
		t.Fatal(err)
	}
	if !blocklist.IsBlocked("SexY") {
		t.Error("expected SexY to be blocked")
	}
	if blocklist.IsBlocked("clean") {
		t.Error("expected clean not to be blocked")
	}
}

func TestBlocklistRejectsInvalidRegex(t *testing.T) {
	_, blocklist, _ := newServices(t)
	_, err := blocklist.Add("[a-z")
	if e := apperr.As(err); e == nil || e.Kind != apperr.KindBadRequest {
		t.Errorf("want bad_request, got %v", err)
	}
}

func TestUpdateUserRoleAndPassword(t *testing.T) {
	users := NewUserService(storage.NewUserRepository(newTestDB(t)), func() time.Time { return time.Unix(0, 0) })
	if _, err := users.Create("admin@x", "adminpass1", domain.RoleAdmin); err != nil {
		t.Fatal(err)
	}
	u, err := users.Create("bob@x", "bobpass12", domain.RoleReader)
	if err != nil {
		t.Fatal(err)
	}

	op := domain.RoleOperator
	pw := "newpass123"
	updated, err := users.Update(u.ID, &op, &pw)
	if err != nil || updated.Role != domain.RoleOperator {
		t.Fatalf("update failed: %v (err=%v)", updated, err)
	}
	if _, err := users.Authenticate("bob@x", "newpass123"); err != nil {
		t.Errorf("login with new password failed: %v", err)
	}
	if _, err := users.Authenticate("bob@x", "bobpass12"); err == nil {
		t.Error("old password should no longer work")
	}
}

func TestCannotDemoteLastAdmin(t *testing.T) {
	users := NewUserService(storage.NewUserRepository(newTestDB(t)), func() time.Time { return time.Unix(0, 0) })
	admin, _ := users.Create("admin@x", "adminpass1", domain.RoleAdmin)
	reader := domain.RoleReader
	_, err := users.Update(admin.ID, &reader, nil)
	if e := apperr.As(err); e == nil || e.Kind != apperr.KindBadRequest {
		t.Errorf("want bad_request demoting last admin, got %v", err)
	}
}

func deterministicSource() *fixedSource { return &fixedSource{} }

// fixedSource is a tiny deterministic math/rand source for reproducible tests.
type fixedSource struct{ n int64 }

func (s *fixedSource) Int63() int64 { s.n += 2862933555777941757; return s.n & ((1 << 63) - 1) }
func (s *fixedSource) Seed(int64)   {}
