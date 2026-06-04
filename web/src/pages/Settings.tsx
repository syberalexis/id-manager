import { useEffect, useState } from "react";
import { Save, Link2, Loader2, LogIn, Plug } from "lucide-react";
import { api, HttpError, type LDAPTestConfig } from "../api";
import type { Settings as SettingsT } from "../types";
import { useToast } from "../toast";
import { useAuth } from "../auth";
import { PageHeader, Spinner } from "../components/ui";

const ldapFields: { key: keyof SettingsT; label: string; placeholder: string; hint?: string }[] = [
  { key: "ldap_url", label: "URL", placeholder: "ldaps://ad.exemple.com:636" },
  { key: "ldap_bind_dn", label: "Bind DN", placeholder: "CN=svc,OU=Service,DC=exemple,DC=com" },
  { key: "ldap_base_dn", label: "Base DN", placeholder: "OU=Users,DC=exemple,DC=com" },
  { key: "ldap_user_attr", label: "Attribut de login", placeholder: "sAMAccountName", hint: "Champ comparé à l'email/identifiant saisi" },
  { key: "ldap_admin_group", label: "Groupe → admin", placeholder: "CN=IDM-Admins,OU=Groups,DC=exemple,DC=com", hint: "DN ou CN du groupe" },
  { key: "ldap_operator_group", label: "Groupe → operator", placeholder: "CN=IDM-Operators,OU=Groups,DC=exemple,DC=com", hint: "DN ou CN du groupe" },
  { key: "ldap_reader_group", label: "Groupe → reader", placeholder: "CN=IDM-Readers,OU=Groups,DC=exemple,DC=com", hint: "DN ou CN du groupe" },
];

export default function Settings() {
  const toast = useToast();
  const { refresh } = useAuth();
  const [settings, setSettings] = useState<SettingsT | null>(null);
  const [ldapPassword, setLdapPassword] = useState("");
  const [saving, setSaving] = useState(false);
  const [testingLdap, setTestingLdap] = useState(false);

  useEffect(() => {
    api
      .getSettings()
      .then(setSettings)
      .catch((err) => toast.error(err instanceof HttpError ? err.message : "Chargement impossible"));
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, []);

  function patchField<K extends keyof SettingsT>(key: K, value: SettingsT[K]) {
    setSettings((s) => (s ? { ...s, [key]: value } : s));
  }

  // Renders one LDAP text field by key (order is composed explicitly in the form below).
  function ldapField(key: (typeof ldapFields)[number]["key"]) {
    const f = ldapFields.find((x) => x.key === key)!;
    return (
      <label className="field" key={key}>
        <span>{f.label}</span>
        <input className="mono" value={settings?.[key] as string} onChange={(e) => patchField(key, e.target.value)} placeholder={f.placeholder} />
        {f.hint && <small>{f.hint}</small>}
      </label>
    );
  }

  async function save() {
    if (!settings) return;
    setSaving(true);
    const patch: Record<string, string> = {
      association_enabled: String(settings.association_enabled),
      ldap_login_enabled: String(settings.ldap_login_enabled),
      ldap_url: settings.ldap_url,
      ldap_starttls: String(settings.ldap_starttls),
      ldap_bind_dn: settings.ldap_bind_dn,
      ldap_base_dn: settings.ldap_base_dn,
      ldap_user_attr: settings.ldap_user_attr,
      ldap_admin_group: settings.ldap_admin_group,
      ldap_operator_group: settings.ldap_operator_group,
      ldap_reader_group: settings.ldap_reader_group,
    };
    if (ldapPassword) patch.ldap_bind_password = ldapPassword;
    try {
      const updated = await api.updateSettings(patch);
      setSettings(updated);
      setLdapPassword("");
      await refresh();
      toast.ok("Paramètres enregistrés");
    } catch (err) {
      toast.error(err instanceof HttpError ? err.message : "Enregistrement impossible");
    } finally {
      setSaving(false);
    }
  }

  async function testLdap() {
    if (!settings) return;
    setTestingLdap(true);
    const cfg: LDAPTestConfig = {
      url: settings.ldap_url,
      startTls: settings.ldap_starttls,
      bindDn: settings.ldap_bind_dn,
      bindPassword: ldapPassword,
      baseDn: settings.ldap_base_dn,
      userAttr: settings.ldap_user_attr,
      adminGroup: settings.ldap_admin_group,
      operatorGroup: settings.ldap_operator_group,
      readerGroup: settings.ldap_reader_group,
    };
    try {
      await api.ldapTest(cfg);
      toast.ok("Connexion LDAP réussie");
    } catch (err) {
      toast.error(err instanceof HttpError ? err.message : "Test LDAP échoué");
    } finally {
      setTestingLdap(false);
    }
  }

  if (!settings) return <Spinner label="Chargement…" />;

  return (
    <>
      <PageHeader
        title="Paramètres"
        subtitle="Association utilisateur et authentification."
        actions={
          <button className="btn btn-primary" onClick={save} disabled={saving} type="button">
            {saving ? <Loader2 className="spin" size={18} /> : <Save size={18} />} Enregistrer
          </button>
        }
      />

      <section className="card">
        <div className="card-head">
          <h2>
            <Link2 size={18} /> Association utilisateur
          </h2>
        </div>
        <label className="switch-row">
          <span>
            <strong>Lier un identifiant à un utilisateur (nom / prénom)</strong>
            <small>
              Activé : la liaison est gérée ici. Désactivé : à gérer ailleurs (ex. Active Directory,
              plus sécurisé et centralisé).
            </small>
          </span>
          <button
            type="button"
            className={`switch${settings.association_enabled ? " on" : ""}`}
            onClick={() => patchField("association_enabled", !settings.association_enabled)}
            aria-pressed={settings.association_enabled}
          >
            <span className="switch-knob" />
          </button>
        </label>
      </section>

      <section className="card">
        <div className="card-head">
          <h2>
            <LogIn size={18} /> Connexion LDAP
          </h2>
        </div>
        <label className="switch-row">
          <span>
            <strong>Authentifier les utilisateurs via un annuaire LDAP</strong>
            <small>
              Pas de synchronisation : le compte local est créé à la première connexion réussie, avec
              le rôle déduit de son appartenance à l'un des groupes ci-dessous. Les comptes locaux
              (ex. l'admin initial) restent utilisables.
            </small>
          </span>
          <button
            type="button"
            className={`switch${settings.ldap_login_enabled ? " on" : ""}`}
            onClick={() => patchField("ldap_login_enabled", !settings.ldap_login_enabled)}
            aria-pressed={settings.ldap_login_enabled}
          >
            <span className="switch-knob" />
          </button>
        </label>

        <div className="form">
          <div className="field-row">
            {ldapField("ldap_url")}
            <label className="field">
              <span>STARTTLS</span>
              <select
                value={String(settings.ldap_starttls)}
                onChange={(e) => patchField("ldap_starttls", e.target.value === "true")}
              >
                <option value="false">Désactivé</option>
                <option value="true">Activé (upgrade ldap:// en TLS)</option>
              </select>
              <small>Chiffre une connexion ld:// en clair. Inutile avec ldaps://.</small>
            </label>
          </div>
          <div className="field-row">
            {ldapField("ldap_bind_dn")}
            <label className="field">
              <span>Mot de passe du compte de service</span>
              <input
                type="password"
                value={ldapPassword}
                onChange={(e) => setLdapPassword(e.target.value)}
                placeholder={settings.ldap_bind_password === "********" ? "•••••••• (inchangé si laissé vide)" : "mot de passe du bind"}
              />
            </label>
          </div>
          <div className="field-row">
            {ldapField("ldap_base_dn")}
            {ldapField("ldap_user_attr")}
          </div>
          <div className="field-row">
            {ldapField("ldap_admin_group")}
            {ldapField("ldap_operator_group")}
          </div>
          <div className="field-row">
            {ldapField("ldap_reader_group")}
            <div className="field" />
          </div>

          <div className="btn-row">
            <button className="btn btn-ghost" onClick={testLdap} disabled={testingLdap} type="button">
              {testingLdap ? <Loader2 className="spin" size={18} /> : <Plug size={18} />} Tester la connexion
            </button>
            <small className="hint">
              Teste avec les valeurs du formulaire (mot de passe enregistré conservé si laissé vide).
            </small>
          </div>
        </div>
      </section>
    </>
  );
}
