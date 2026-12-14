# Tasks

## 1. OpenSpec proposal

- [x] 1.1 Author `.openspec.yaml`, `proposal.md`, `design.md`, `specs/ldap-auth/spec.md`, and `tasks.md` for the LDAP login change.
- [x] 1.2 Validate the change with `openspec validate add-ldap-login --strict` and review `openspec status add-ldap-login`.

## 2. Dependency, config, and schema

- [x] 2.1 Add `github.com/go-ldap/ldap/v3` to `go.mod`/`go.sum`; verify with `GONOSUMCHECK='*' GONOSUMDB='*' GOFLAGS='-mod=mod' go mod tidy`.
- [x] 2.2 Add the Grafana-style `LDAP` config struct with `mapstructure`/`json`/`yaml` tags and YAML block in `rpc/basis`; verify with `GONOSUMCHECK='*' GONOSUMDB='*' GOFLAGS='-mod=mod' go build ./rpc/basis/...`.
- [x] 2.3 Add re-appliable `scripts/012_ldap_identity.sql` and extend user model/repository columns and identity lookup; verify existing `go test ./...` passes.

## 3. RPC LDAP authentication

- [x] 3.1 Implement the LDAP client with bind/search/user-bind, TLS modes, CA/skip-verify, and escaped filters; verify with new unit tests for success, bad password, search failure, and metacharacter escaping.
- [x] 3.2 Implement find-or-create with default role assignment and disabled-account rejection; verify with user service/repository tests.
- [x] 3.3 Add `LdapLoginReq` and `LdapLogin` to `user.proto`, regenerate pb files, and reuse a shared token/response helper; verify with `go build ./rpc/basis/...`.

## 4. Gateway and frontend

- [x] 4.1 Add captcha-gated `POST /ldap-login` handler and public route; verify with a gateway handler test and `GONOSUMCHECK='*' GONOSUMDB='*' go test ./...`.
- [x] 4.2 Add `ldapLoginApi` and an LDAP tab to the login page reusing existing form/captcha/token flow; verify with `cd web && npm test -- --run` and a manual login-page check.

## 5. Documentation and verification

- [x] 5.1 Document LDAP config, CA certs, migration, and `make reconfig` in `DEPLOY.md`; check off completed tasks in `tasks.md`.
- [x] 5.2 Run `GONOSUMCHECK='*' GONOSUMDB='*' GOFLAGS='-mod=mod' go build ./rpc/basis/...`, `GONOSUMCHECK='*' GONOSUMDB='*' go vet ./...`, `GONOSUMCHECK='*' GONOSUMDB='*' go test ./...`, and `cd web && npm test -- --run`.
- [ ] 5.3 Perform an end-to-end check with a real LDAP server: captcha + `/ldap-login`, local user creation with default roles, protected route access with the token, unchanged `/login`, and generic failure for bad credentials.
- [ ] 5.4 After implementation is verified, run `openspec validate add-ldap-login --strict` and `openspec archive add-ldap-login`.
