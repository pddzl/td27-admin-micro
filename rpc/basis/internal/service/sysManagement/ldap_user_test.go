package sysManagement

import (
	"context"
	"testing"

	"td27/rpc/basis/internal/config"
	"td27/rpc/basis/internal/model/common"
	"td27/rpc/basis/internal/model/sysManagement"
)

type stubUserRepo struct {
	byDN      map[string]*sysManagement.UserModel
	byName    map[string]*sysManagement.UserModel
	created   []*sysManagement.UserModel
	linkedDNs map[uint]string
}

func newStubUserRepo() *stubUserRepo {
	return &stubUserRepo{
		byDN:      map[string]*sysManagement.UserModel{},
		byName:    map[string]*sysManagement.UserModel{},
		linkedDNs: map[uint]string{},
	}
}

func (r *stubUserRepo) FindOne(context.Context, uint) (*sysManagement.UserModel, error) { return nil, nil }
func (r *stubUserRepo) FindOneByUsername(_ context.Context, username string) (*sysManagement.UserModel, error) {
	return r.byName[username], nil
}
func (r *stubUserRepo) FindOneByLDAPDN(_ context.Context, dn string) (*sysManagement.UserModel, error) {
	return r.byDN[dn], nil
}
func (r *stubUserRepo) FindOneWithRoles(context.Context, uint) (*sysManagement.UserModel, error) {
	return nil, nil
}
func (r *stubUserRepo) List(context.Context, *common.PageInfo, *uint) ([]*sysManagement.UserModel, int64, error) {
	return nil, 0, nil
}
func (r *stubUserRepo) Create(_ context.Context, user *sysManagement.UserModel) error {
	user.ID = uint(len(r.created) + 1)
	r.created = append(r.created, user)
	return nil
}
func (r *stubUserRepo) Update(context.Context, *sysManagement.UserModel) error { return nil }
func (r *stubUserRepo) Delete(context.Context, uint) error                    { return nil }
func (r *stubUserRepo) UpdatePassword(context.Context, uint, string) error    { return nil }
func (r *stubUserRepo) SetLDAPDN(_ context.Context, id uint, dn string) error {
	r.linkedDNs[id] = dn
	return nil
}
func (r *stubUserRepo) ToggleActive(context.Context, uint, bool) error { return nil }
func (r *stubUserRepo) CountByRoleID(context.Context, uint) (int64, error) {
	return 0, nil
}

type stubRoleRepo struct {
	assigned map[uint][]uint
}

func newStubRoleRepo() *stubRoleRepo {
	return &stubRoleRepo{assigned: map[uint][]uint{}}
}

func (r *stubRoleRepo) FindOne(context.Context, uint) (*sysManagement.RoleModel, error) {
	return &sysManagement.RoleModel{}, nil
}
func (r *stubRoleRepo) FindOneWithChildren(context.Context, uint) (*sysManagement.RoleModel, error) {
	return nil, nil
}
func (r *stubRoleRepo) FindAll(context.Context) ([]*sysManagement.RoleModel, error) { return nil, nil }
func (r *stubRoleRepo) List(context.Context, *common.PageInfo) ([]*sysManagement.RoleModel, int64, error) {
	return nil, 0, nil
}
func (r *stubRoleRepo) Create(context.Context, *sysManagement.RoleModel) error { return nil }
func (r *stubRoleRepo) Update(context.Context, *sysManagement.RoleModel) error { return nil }
func (r *stubRoleRepo) Delete(context.Context, uint) error                     { return nil }
func (r *stubRoleRepo) AssignPermissions(context.Context, uint, []uint) error  { return nil }
func (r *stubRoleRepo) GetPermissions(context.Context, uint) ([]uint, error)   { return nil, nil }
func (r *stubRoleRepo) GetUserRoles(context.Context, uint) ([]*sysManagement.RoleModel, error) {
	return nil, nil
}
func (r *stubRoleRepo) GetRolesByUserIDs(context.Context, []uint) (map[uint][]*sysManagement.RoleModel, error) {
	return nil, nil
}
func (r *stubRoleRepo) AssignUserRoles(_ context.Context, userID uint, roleIDs []uint) error {
	r.assigned[userID] = roleIDs
	return nil
}

func TestResolveLDAPUserCreatesWithDefaultRoles(t *testing.T) {
	userRepo := newStubUserRepo()
	roleRepo := newStubRoleRepo()
	svc := NewUserService(userRepo, roleRepo)
	cfg := config.LDAP{AllowSignUp: true, DefaultRoleIDs: []uint{7, 9}}
	identity := &LDAPIdentity{DN: "uid=alice,dc=example,dc=com", Username: "alice", Email: "alice@example.com"}

	user, err := svc.ResolveLDAPUser(context.Background(), identity, cfg)
	if err != nil {
		t.Fatalf("ResolveLDAPUser() error = %v", err)
	}
	if user == nil || user.Username != "alice" || user.Email != "alice@example.com" || user.LDAPDN != identity.DN {
		t.Fatalf("unexpected user: %+v", user)
	}
	if len(userRepo.created) != 1 {
		t.Fatalf("created %d users, want 1", len(userRepo.created))
	}
	if roles := roleRepo.assigned[user.ID]; len(roles) != 2 || roles[0] != 7 || roles[1] != 9 {
		t.Fatalf("assigned roles = %v, want [7 9]", roles)
	}
}

func TestResolveLDAPUserReusesExistingAccount(t *testing.T) {
	existing := &sysManagement.UserModel{Username: "alice"}
	existing.ID = 42
	userRepo := newStubUserRepo()
	userRepo.byName["alice"] = existing
	svc := NewUserService(userRepo, newStubRoleRepo())
	identity := &LDAPIdentity{DN: "uid=alice,dc=example,dc=com", Username: "alice"}

	user, err := svc.ResolveLDAPUser(context.Background(), identity, config.LDAP{AllowSignUp: true})
	if err != nil || user != existing {
		t.Fatalf("ResolveLDAPUser() = (%+v, %v), want existing user", user, err)
	}
	if len(userRepo.created) != 0 || userRepo.linkedDNs[existing.ID] != identity.DN {
		t.Fatalf("unexpected side effects: created=%d links=%v", len(userRepo.created), userRepo.linkedDNs)
	}
}

func TestResolveLDAPUserRequiresSignUpForNewUsers(t *testing.T) {
	svc := NewUserService(newStubUserRepo(), newStubRoleRepo())
	identity := &LDAPIdentity{DN: "uid=alice,dc=example,dc=com", Username: "alice"}

	user, err := svc.ResolveLDAPUser(context.Background(), identity, config.LDAP{AllowSignUp: false})
	if err != nil || user != nil {
		t.Fatalf("ResolveLDAPUser() = (%+v, %v), want (nil, nil)", user, err)
	}
}
