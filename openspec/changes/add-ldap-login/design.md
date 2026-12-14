## Context

td27 currently authenticates local users by password: the gateway verifies a captcha and calls gRPC `User.Login`, which verifies bcrypt/legacy-MD5, checks the account is active, loads roles, and issues an HS256 JWT. The company's authoritative directory is LDAPv3 (OpenLDAP/Active Directory). The new flow must reuse the existing captcha, JWT, RBAC, and token blocklist while verifying credentials against LDAP.

Confirmed choices: a separate `POST /ldap-login` endpoint, Grafana-style LDAP configuration, and automatic creation of a local td27 user with configured default roles when no account matches.

## Goals / Non-Goals

**Goals:**
- Authenticate company LDAP accounts without changing the local password login flow.
- Support LDAPS and StartTLS with certificate validation, a custom CA, and an explicit skip-verify dev option.
- Create local users on first successful LDAP login and assign configured default roles.
- Keep LDAP failures generic and avoid leaking directory details or credentials.

**Non-Goals:**
- LDAP group-to-role synchronization or ongoing role sync.
- Disabling local password login or migrating existing passwords.
- OAuth2/OIDC/SSO and multi-server failover configuration.

## Decisions

1. **Authenticate in `rpc/basis`, not the gateway.** The gateway already delegates credential verification and JWT issuance to `rpc/basis`; adding LDAP there keeps token creation, active checks, and role loading in one layer. Rejected: direct LDAP calls from the gateway would duplicate business logic and bypass existing RPC error/status conventions.

2. **Use `github.com/go-ldap/ldap/v3`.** It is the widely used pure-Go LDAPv3 client matching Grafana's own integration style. Rejected: implementing LDAP bind/search manually over `net` would be error-prone; `golang.org/x/crypto` provides no LDAP client.

3. **Search-bind then user-bind (Grafana style).** Bind with a configured read-only service DN, search the configured base DNs with an escaped filter, then bind as the found DN with the supplied password. Rejected: direct DN-template bind would not support arbitrary directory layouts or username/email filters.

4. **LDAPS and StartTLS, no implicit plaintext.** `use-ssl` selects LDAPS (default port 636), `start-tls` upgrades a plain connection (default port 389), validation is on by default, a `root-ca-cert` may supply a private CA, and `ssl-skip-verify` must be explicitly enabled to disable verification. Rejected: allowing plaintext by default would expose credentials.

5. **Find-or-create with a stable LDAP identity.** Match an existing local user by the mapped username/email first, then by a stored LDAP DN. If `allow-sign-up` is true and no user exists, create one with an unusable random password hash, store the LDAP DN, and assign `default-role-ids`. Rejected: matching by DN alone would break when a local account was created before LDAP; auto-creation without roles would leave users without access.

6. **Reuse existing JWT and user mapping.** Extract a shared helper from `UserLogic.Login` for token/response construction rather than duplicating it. Rejected: a separate LDAP token path risks divergent claims or expiry behavior.

7. **Separate public route, same captcha.** `/ldap-login` mirrors `/login` validation and captcha consumption so both methods have equal abuse protection. Rejected: reusing `/login` with a mode flag would change its request contract and existing clients.

## Risks / Trade-offs

- **LDAP injection**: user input MUST be escaped before interpolation into `search_filter`. Mitigation: use the library's escape helper and unit-test special characters.
- **Credential exposure**: bind password lives in gitignored config and is never logged. Mitigation: document `make secret`/`make reconfig`; generic errors only on auth failure.
- **TLS misconfiguration**: strict validation by default can fail against self-signed directories. Mitigation: configurable CA path; skip-verify is explicit and documented as dev-only.
- **Schema compatibility**: new column requires a re-appliable migration and updates to shared user SELECTs. Mitigation: additive nullable column, unique index on non-null values, reuse `userColumns`.
- **Stale role expectations**: default roles apply only at creation. Mitigation: document that later role changes are managed through existing admin APIs.

## Migration Plan

1. Apply `scripts/012_ldap_identity.sql` with `psql` before deploying code (safe to re-apply).
2. Add the LDAP block to gitignored `deploy/k8s-configs/basis.yaml`; run `make reconfig` to update Secrets and restart services.
3. Deploy the new images and verify `/login` still works before enabling LDAP accounts.

## Open Questions

- (None)
