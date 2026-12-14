# Spec Delta

## Purpose

LDAP authentication allows company directory accounts to sign in to td27 through a dedicated endpoint while reusing the existing captcha, JWT, and local RBAC mechanisms.

## ADDED Requirements

### Requirement: LDAP credential authentication
The system SHALL authenticate a submitted username and password against the configured LDAP directory before issuing a td27 session.

#### Scenario: Valid LDAP credentials
- **WHEN** a user submits valid LDAP credentials to the LDAP login endpoint
- **THEN** the system SHALL locate the user entry in the configured directory using the configured search filter and base DNs
- **AND** the system SHALL verify the password by binding to the directory as that user

#### Scenario: Invalid LDAP credentials
- **WHEN** the submitted username or password is not accepted by the directory
- **THEN** the system SHALL reject the login
- **AND** the response SHALL NOT reveal whether the username or password was wrong

#### Scenario: LDAP directory unavailable
- **WHEN** the directory cannot be reached or the configured bind credentials are rejected
- **THEN** the system SHALL reject the login with a generic authentication failure
- **AND** the response SHALL NOT disclose directory host, bind DN, or internal error details

### Requirement: LDAP input handling
The system SHALL prevent LDAP filter injection from user-supplied login input.

#### Scenario: Filter metacharacters in username
- **WHEN** a username contains LDAP filter metacharacters such as parentheses, asterisks, or backslashes
- **THEN** the system SHALL escape the value before constructing the search filter
- **AND** the escaped value SHALL be treated as a literal in the directory search

### Requirement: Local user find-or-create
On successful LDAP authentication the system SHALL resolve the identity to a local td27 user and SHALL create one when sign-up is enabled and no match exists.

#### Scenario: Existing local user
- **WHEN** a local user matches the mapped LDAP username or email, or the stored LDAP identity
- **THEN** the system SHALL reuse that user and SHALL NOT create a duplicate account

#### Scenario: New LDAP user with sign-up enabled
- **WHEN** no local user matches a successfully authenticated LDAP identity and sign-up is enabled
- **THEN** the system SHALL create a local user with a non-usable local password
- **AND** the system SHALL store the LDAP identity for subsequent logins
- **AND** the system SHALL assign the configured default roles to the new user

#### Scenario: New LDAP user with sign-up disabled
- **WHEN** no local user matches a successfully authenticated LDAP identity and sign-up is disabled
- **THEN** the system SHALL reject the login without creating a local user

#### Scenario: Disabled local account
- **WHEN** the resolved local user is deactivated
- **THEN** the system SHALL reject the login without issuing a token

### Requirement: LDAP transport security
The system SHALL protect LDAP credentials in transit using TLS unless explicitly configured otherwise for development.

#### Scenario: LDAPS or StartTLS enabled
- **WHEN** LDAPS or StartTLS is enabled
- **THEN** the system SHALL validate the directory server certificate against system trust or the configured CA certificate
- **AND** the system SHALL NOT accept an untrusted certificate unless skip-verify is explicitly enabled

#### Scenario: TLS verification skipped
- **WHEN** skip-verify is explicitly enabled
- **THEN** the system SHALL accept an untrusted directory certificate for that configuration

### Requirement: LDAP login session
The LDAP login endpoint SHALL use the same captcha and session behavior as the existing local login endpoint.

#### Scenario: Captcha required
- **WHEN** a client submits an LDAP login request with a missing or invalid captcha
- **THEN** the system SHALL reject the request before contacting the LDAP directory

#### Scenario: Successful login response
- **WHEN** LDAP authentication and local user resolution succeed
- **THEN** the system SHALL return a JWT and user information in the same response shape as local login
- **AND** the returned token SHALL be accepted by existing protected endpoints
