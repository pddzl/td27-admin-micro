-- LDAP identity support: link local users to their company directory entry.
-- Safe to re-apply: column and index are created only when missing.

ALTER TABLE sys_management_user
    ADD COLUMN IF NOT EXISTS ldap_dn TEXT;

CREATE UNIQUE INDEX IF NOT EXISTS idx_sys_management_user_ldap_dn
    ON sys_management_user (ldap_dn)
    WHERE ldap_dn IS NOT NULL;
