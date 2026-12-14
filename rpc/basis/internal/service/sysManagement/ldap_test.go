package sysManagement

import (
	"errors"
	"testing"

	ldapv3 "github.com/go-ldap/ldap/v3"

	"td27/rpc/basis/internal/config"
)

type fakeLDAPConn struct {
	binds     [][2]string
	searchReq *ldapv3.SearchRequest
	entries   []*ldapv3.Entry
	searchErr error
	closeErr  error
}

func (c *fakeLDAPConn) Bind(username, password string) error {
	c.binds = append(c.binds, [2]string{username, password})
	if len(c.binds) == 2 && password == "wrong" {
		return errors.New("invalid credentials")
	}
	return nil
}

func (c *fakeLDAPConn) Search(req *ldapv3.SearchRequest) (*ldapv3.SearchResult, error) {
	c.searchReq = req
	if c.searchErr != nil {
		return nil, c.searchErr
	}
	return &ldapv3.SearchResult{Entries: c.entries}, nil
}

func (c *fakeLDAPConn) Close() error { return c.closeErr }

type fakeConnector struct {
	conn *fakeLDAPConn
	err  error
}

func (f fakeConnector) Dial(config.LDAP) (ldapConnection, error) {
	if f.err != nil {
		return nil, f.err
	}
	return f.conn, nil
}

func testLDAPConfig() config.LDAP {
	return config.LDAP{
		Enabled:       true,
		Host:          "ldap.example.com",
		Port:          389,
		BindDN:        "cn=admin,dc=example,dc=com",
		BindPassword:  "secret",
		SearchBaseDNs: []string{"ou=people,dc=example,dc=com"},
		SearchFilter:  "(uid=%s)",
		Attributes: config.LDAPAttributes{
			Username: "uid",
			Email:    "mail",
			Name:     "cn",
		},
	}
}

func TestLDAPServiceAuthenticate(t *testing.T) {
	entry := ldapv3.NewEntry("uid=alice,ou=people,dc=example,dc=com", map[string][]string{
		"uid":   {"alice"},
		"mail":  {"alice@example.com"},
		"cn":    {"Alice"},
	})
	conn := &fakeLDAPConn{entries: []*ldapv3.Entry{entry}}
	svc := &LDAPService{cfg: testLDAPConfig(), connector: fakeConnector{conn: conn}}

	identity, err := svc.Authenticate("alice", "password")
	if err != nil {
		t.Fatalf("Authenticate() error = %v", err)
	}
	if identity.DN != entry.DN || identity.Username != "alice" || identity.Email != "alice@example.com" || identity.Name != "Alice" {
		t.Fatalf("unexpected identity: %+v", identity)
	}
	if len(conn.binds) != 2 {
		t.Fatalf("expected service bind and user bind, got %d binds", len(conn.binds))
	}
	if conn.binds[0][0] != "cn=admin,dc=example,dc=com" || conn.binds[1][0] != entry.DN || conn.binds[1][1] != "password" {
		t.Fatalf("unexpected bind sequence: %+v", conn.binds)
	}
	if conn.searchReq.Filter != "(uid=alice)" {
		t.Fatalf("unexpected search filter: %s", conn.searchReq.Filter)
	}
}

func TestLDAPServiceAuthenticateEscapesFilter(t *testing.T) {
	conn := &fakeLDAPConn{entries: []*ldapv3.Entry{
		ldapv3.NewEntry("uid=special,dc=example,dc=com", map[string][]string{"uid": {"special"}}),
	}}
	svc := &LDAPService{cfg: testLDAPConfig(), connector: fakeConnector{conn: conn}}

	if _, err := svc.Authenticate("a*b(c)", "password"); err != nil {
		t.Fatalf("Authenticate() error = %v", err)
	}
	if got, want := conn.searchReq.Filter, `(uid=a\2ab\28c\29)`; got != want {
		t.Fatalf("escaped filter = %q, want %q", got, want)
	}
}

func TestLDAPServiceRejectsFailures(t *testing.T) {
	tests := []struct {
		name      string
		cfg       config.LDAP
		connector ldapConnector
	}{
		{
			name:      "disabled",
			cfg:       config.LDAP{},
			connector: fakeConnector{conn: &fakeLDAPConn{}},
		},
		{
			name:      "dial error",
			cfg:       testLDAPConfig(),
			connector: fakeConnector{err: errors.New("unreachable")},
		},
		{
			name: "not found",
			cfg:  testLDAPConfig(),
			connector: fakeConnector{conn: &fakeLDAPConn{}},
		},
		{
			name: "invalid password",
			cfg:  testLDAPConfig(),
			connector: fakeConnector{conn: &fakeLDAPConn{entries: []*ldapv3.Entry{
				ldapv3.NewEntry("uid=alice,dc=example,dc=com", map[string][]string{"uid": {"alice"}}),
			}}},
		},
		{
			name: "filter without placeholder",
			cfg: func() config.LDAP {
				c := testLDAPConfig()
				c.SearchFilter = "uid=alice"
				return c
			}(),
			connector: fakeConnector{conn: &fakeLDAPConn{}},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			svc := &LDAPService{cfg: tt.cfg, connector: tt.connector}
			identity, err := svc.Authenticate("alice", "wrong")
			if !errors.Is(err, errLDAPAuthFailed) || identity != nil {
				t.Fatalf("Authenticate() = (%+v, %v), want generic failure", identity, err)
			}
		})
	}
}
