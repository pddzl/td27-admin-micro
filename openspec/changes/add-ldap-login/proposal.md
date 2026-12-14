# Proposal

## Why

Users must currently authenticate with a locally stored password, but the organization's authoritative identity store is LDAP. A dedicated LDAP login method lets company accounts sign in without changing the existing local password flow.

## What Changes

- Add a captcha-gated `POST /ldap-login` endpoint alongside the unchanged `POST /login`.
- Add a Grafana-style LDAP configuration to `rpc/basis`: server host/port, LDAPS or StartTLS, CA/skip-verify, search bind DN/password, search filter and base DNs, attribute mapping, sign-up toggle, and default role IDs.
- Authenticate by binding to LDAP with the submitted credentials, returning a generic failure on invalid credentials or directory outages.
- Find or create a matching local td27 user on successful LDAP authentication; on first creation assign configured default roles while local RBAC remains authoritative.
- Add a new gRPC `LdapLogin` method, a schema migration for the LDAP identity, and an LDAP tab in the Vue login page.

## Capabilities

### New Capabilities
- `ldap-auth`: LDAP-based authentication, local user find-or-create, default role assignment, and credential/TLS handling.

### Modified Capabilities
- (N/A)

## Impact

- Code: `rpc/basis` (config, proto, logic/service/repository), `api/gateway` (handler/route), `web` (API client, login page).
- New dependency: `github.com/go-ldap/ldap/v3`.
- Database: new re-appliable migration adding an LDAP identity column to `sys_management_user`.
- Deployment: LDAP settings and bind credentials in gitignored `deploy/k8s-configs/basis.yaml`; pods need network access to the LDAP server.

## Non-goals

- Replacing or disabling local password login.
- LDAP group-to-role synchronization; roles are assigned once from configured defaults and managed locally afterwards.
- OAuth2, SSO, or self-service sign-up beyond successful LDAP authentication.
