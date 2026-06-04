export type IdentifierType = "NAME_BASED" | "RANDOM_PATTERN" | "MANUAL" | "AD";
export type Role = "admin" | "operator" | "reader";

// Ordered permission level; higher rank includes lower-rank abilities.
export const roleRank: Record<Role, number> = { reader: 1, operator: 2, admin: 3 };

export interface Identifier {
  id: number;
  value: string;
  type: IdentifierType;
  associatedFirstName?: string;
  associatedLastName?: string;
  createdAt: string;
}

export interface BlockedPattern {
  id: number;
  pattern: string;
  createdAt: string;
}

export interface ApiError {
  error: string;
  message: string;
}

export type GenerateRequest =
  | { type: "NAME_BASED"; firstName: string; lastName: string; pattern: string }
  | { type: "RANDOM_PATTERN"; pattern: string; firstName?: string; lastName?: string };

export interface Me {
  subject: string;
  role: Role;
  viaApiToken: boolean;
  associationEnabled: boolean;
}

export interface User {
  id: number;
  email: string;
  role: Role;
  createdAt: string;
}

export interface ApiToken {
  id: number;
  name: string;
  role: Role;
  createdAt: string;
  lastUsedAt?: string;
}

export interface CreatedToken extends ApiToken {
  token: string;
}

export interface Settings {
  association_enabled: boolean;
  ad_url: string;
  ad_bind_dn: string;
  ad_bind_password: string;
  ad_base_dn: string;
  ad_filter: string;
  ad_attribute: string;
  ad_firstname_attr: string;
  ad_lastname_attr: string;
  ldap_login_enabled: boolean;
  ldap_url: string;
  ldap_starttls: boolean;
  ldap_bind_dn: string;
  ldap_bind_password: string;
  ldap_base_dn: string;
  ldap_user_attr: string;
  ldap_admin_group: string;
  ldap_operator_group: string;
  ldap_reader_group: string;
}

export interface ADTestResult {
  found: number;
  sample: { value: string; firstName?: string; lastName?: string }[];
}

export interface ImportSummary {
  total: number;
  imported: number;
  skipped: number;
}
