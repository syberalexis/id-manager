import type {
  ADTestResult,
  ApiToken,
  BlockedPattern,
  CreatedToken,
  GenerateRequest,
  Identifier,
  IdentifierType,
  ImportSummary,
  Me,
  Role,
  Settings,
  User,
} from "./types";

// HttpError carries the server's {error, message} so the UI can show a precise reason.
export class HttpError extends Error {
  code: string;
  status: number;
  constructor(status: number, code: string, message: string) {
    super(message);
    this.code = code;
    this.status = status;
  }
}

// Emitted on any 401 so the auth context can drop the session and show the login screen.
export const UNAUTHORIZED_EVENT = "idm-unauthorized";

async function request<T>(url: string, init?: RequestInit): Promise<T> {
  const res = await fetch(url, {
    ...init,
    headers: init?.body ? { "Content-Type": "application/json" } : undefined,
  });
  if (!res.ok) {
    let code = res.statusText;
    let message = res.statusText;
    try {
      const body = await res.json();
      code = body.error ?? code;
      message = body.message ?? message;
    } catch {
      /* keep statusText */
    }
    if (res.status === 401) window.dispatchEvent(new CustomEvent(UNAUTHORIZED_EVENT));
    throw new HttpError(res.status, code, message);
  }
  if (res.status === 204) return undefined as T;
  return res.json() as Promise<T>;
}

const body = (v: unknown) => JSON.stringify(v);

export const api = {
  // auth
  authConfig: () => request<{ ldapLoginEnabled: boolean }>("/api/auth/config"),
  me: () => request<Me>("/api/auth/me"),
  login: (email: string, password: string) =>
    request<Me>("/api/auth/login", { method: "POST", body: body({ email, password }) }),
  logout: () => request<void>("/api/auth/logout", { method: "POST", body: body({}) }),

  // identifiers
  listIdentifiers: () => request<Identifier[]>("/api/identifiers"),
  generate: (req: GenerateRequest) =>
    request<Identifier>("/api/identifiers/generate", { method: "POST", body: body(req) }),
  addIdentifier: (value: string, type: IdentifierType, firstName?: string, lastName?: string) =>
    request<Identifier>("/api/identifiers", { method: "POST", body: body({ value, type, firstName, lastName }) }),
  deleteIdentifier: (id: number) => request<void>(`/api/identifiers/${id}`, { method: "DELETE" }),

  // blocklist
  listBlocklist: () => request<BlockedPattern[]>("/api/blocklist"),
  addBlocked: (pattern: string) =>
    request<BlockedPattern>("/api/blocklist", { method: "POST", body: body({ pattern }) }),
  deleteBlocked: (id: number) => request<void>(`/api/blocklist/${id}`, { method: "DELETE" }),

  // users
  listUsers: () => request<User[]>("/api/users"),
  createUser: (email: string, password: string, role: Role) =>
    request<User>("/api/users", { method: "POST", body: body({ email, password, role }) }),
  updateUser: (id: number, patch: { role?: Role; password?: string }) =>
    request<User>(`/api/users/${id}`, { method: "PUT", body: body(patch) }),
  deleteUser: (id: number) => request<void>(`/api/users/${id}`, { method: "DELETE" }),

  // tokens
  listTokens: () => request<ApiToken[]>("/api/tokens"),
  createToken: (name: string, role: Role) =>
    request<CreatedToken>("/api/tokens", { method: "POST", body: body({ name, role }) }),
  deleteToken: (id: number) => request<void>(`/api/tokens/${id}`, { method: "DELETE" }),

  // settings + AD
  getSettings: () => request<Settings>("/api/settings"),
  updateSettings: (patch: Record<string, string>) =>
    request<Settings>("/api/settings", { method: "PUT", body: body(patch) }),
  adTest: (cfg: ADImportConfig) => request<ADTestResult>("/api/ad/test", { method: "POST", body: body(cfg) }),
  adImport: (cfg: ADImportConfig, type: IdentifierType) =>
    request<ImportSummary>("/api/ad/import", { method: "POST", body: body({ ...cfg, type }) }),
  ldapTest: (cfg: LDAPTestConfig) =>
    request<{ ok: boolean; message: string }>("/api/ldap/test", { method: "POST", body: body(cfg) }),
};

// Transient connection payloads — sent with each test/import so the form values being edited are
// used without having to save them first.
export interface ADImportConfig {
  url: string;
  bindDn: string;
  bindPassword: string;
  baseDn: string;
  filter: string;
  attribute: string;
  firstNameAttr: string;
  lastNameAttr: string;
}

export interface LDAPTestConfig {
  url: string;
  startTls: boolean;
  bindDn: string;
  bindPassword: string;
  baseDn: string;
  userAttr: string;
  adminGroup: string;
  operatorGroup: string;
  readerGroup: string;
}
