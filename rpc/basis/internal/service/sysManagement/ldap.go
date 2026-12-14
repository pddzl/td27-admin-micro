package sysManagement

import (
	"crypto/tls"
	"crypto/x509"
	"errors"
	"fmt"
	"net"
	"net/url"
	"os"
	"strings"
	"time"

	"github.com/go-ldap/ldap/v3"

	"td27/rpc/basis/internal/config"
)

const ldapTimeout = 10 * time.Second

var errLDAPAuthFailed = errors.New("ldap authentication failed")

// LDAPIdentity contains the attributes needed to resolve a directory user to a local account.
type LDAPIdentity struct {
	DN       string
	Username string
	Email    string
	Name     string
}

type ldapConnection interface {
	Bind(username, password string) error
	Search(*ldap.SearchRequest) (*ldap.SearchResult, error)
	Close() error
}

type ldapConnector interface {
	Dial(cfg config.LDAP) (ldapConnection, error)
}

type defaultLDAPConnector struct{}

func (defaultLDAPConnector) Dial(cfg config.LDAP) (ldapConnection, error) {
	tlsConfig := &tls.Config{
		ServerName: cfg.Host,
		MinVersion: tls.VersionTLS12,
		InsecureSkipVerify: cfg.SkipVerify, // #nosec G402 -- explicitly configured dev override
	}
	if cfg.RootCACert != "" {
		ca, err := os.ReadFile(cfg.RootCACert)
		if err != nil {
			return nil, fmt.Errorf("read LDAP CA certificate: %w", err)
		}
		pool := x509.NewCertPool()
		if !pool.AppendCertsFromPEM(ca) {
			return nil, errors.New("parse LDAP CA certificate: no PEM certificates found")
		}
		tlsConfig.RootCAs = pool
	}

	scheme := "ldap://"
	if cfg.UseSSL {
		scheme = "ldaps://"
	}
	host := cfg.Host
	if strings.Contains(host, ":") && !strings.HasPrefix(host, "[") {
		host = "[" + host + "]"
	}
	addr := scheme + host + ":" + fmt.Sprintf("%d", cfg.Port)
	if _, err := url.Parse(addr); err != nil {
		return nil, fmt.Errorf("invalid LDAP address: %w", err)
	}

	conn, err := ldap.DialURL(addr,
		ldap.DialWithDialer(&net.Dialer{Timeout: ldapTimeout}),
		ldap.DialWithTLSConfig(tlsConfig),
	)
	if err != nil {
		return nil, err
	}
	conn.SetTimeout(ldapTimeout)

	if cfg.StartTLS {
		if cfg.UseSSL {
			_ = conn.Close()
			return nil, errors.New("LDAP StartTLS and LDAPS cannot both be enabled")
		}
		if err := conn.StartTLS(tlsConfig); err != nil {
			_ = conn.Close()
			return nil, err
		}
	}

	return conn, nil
}

// LDAPService authenticates users against a configured LDAP directory.
type LDAPService struct {
	cfg      config.LDAP
	connector ldapConnector
}

func NewLDAPService(cfg config.LDAP) *LDAPService {
	return &LDAPService{cfg: cfg, connector: defaultLDAPConnector{}}
}

// Authenticate verifies credentials and returns the directory identity of the user.
// All failures are intentionally generic so callers cannot distinguish invalid
// credentials from directory outages.
func (s *LDAPService) Authenticate(username, password string) (*LDAPIdentity, error) {
	if !s.cfg.Enabled || username == "" || password == "" {
		return nil, errLDAPAuthFailed
	}

	conn, err := s.connector.Dial(s.cfg)
	if err != nil {
		return nil, errLDAPAuthFailed
	}
	defer func() { _ = conn.Close() }()

	if err := conn.Bind(s.cfg.BindDN, s.cfg.BindPassword); err != nil {
		return nil, errLDAPAuthFailed
	}

	filter := s.cfg.SearchFilter
	if !strings.Contains(filter, "%s") {
		return nil, errLDAPAuthFailed
	}
	filter = strings.ReplaceAll(filter, "%s", ldap.EscapeFilter(username))

	attrs := []string{"dn"}
	for _, attr := range []string{s.cfg.Attributes.Username, s.cfg.Attributes.Email, s.cfg.Attributes.Name} {
		if attr != "" {
			attrs = append(attrs, attr)
		}
	}

	var entry *ldap.Entry
	for _, baseDN := range s.cfg.SearchBaseDNs {
		if baseDN == "" {
			continue
		}
		result, err := conn.Search(&ldap.SearchRequest{
			BaseDN:       baseDN,
			Scope:        ldap.ScopeWholeSubtree,
			DerefAliases: ldap.NeverDerefAliases,
			SizeLimit:    2,
			TimeLimit:    int(ldapTimeout / time.Second),
			Filter:       filter,
			Attributes:   attrs,
		})
		if err != nil {
			continue
		}
		if len(result.Entries) == 1 {
			entry = result.Entries[0]
			break
		}
	}
	if entry == nil {
		return nil, errLDAPAuthFailed
	}

	if err := conn.Bind(entry.DN, password); err != nil {
		return nil, errLDAPAuthFailed
	}

	identity := &LDAPIdentity{
		DN:       entry.DN,
		Username: firstNonEmpty(entry.GetAttributeValue(s.cfg.Attributes.Username), username),
		Email:    entry.GetAttributeValue(s.cfg.Attributes.Email),
		Name:     entry.GetAttributeValue(s.cfg.Attributes.Name),
	}
	return identity, nil
}

func firstNonEmpty(values ...string) string {
	for _, v := range values {
		if v != "" {
			return v
		}
	}
	return ""
}
