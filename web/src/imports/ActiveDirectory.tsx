import { useEffect, useState } from "react";
import { Plug, DownloadCloud, Loader2 } from "lucide-react";
import { api, HttpError, type ADImportConfig } from "../api";
import type { ADTestResult, IdentifierType, ImportSummary, Settings } from "../types";
import { useToast } from "../toast";
import { Spinner } from "../components/ui";

// Type assigned to the imported identifiers (AD by default).
const importTypes: { value: IdentifierType; label: string }[] = [
  { value: "AD", label: "Active Directory" },
  { value: "MANUAL", label: "Manuel" },
  { value: "NAME_BASED", label: "Patronymique" },
  { value: "RANDOM_PATTERN", label: "Aléatoire" },
];

// Settings keys this module prefills from (env-seeded or previously persisted). Nothing is saved
// here: the import is occasional, so test and import send the form values directly.
type ADKey =
  | "ad_url"
  | "ad_bind_dn"
  | "ad_base_dn"
  | "ad_filter"
  | "ad_attribute"
  | "ad_firstname_attr"
  | "ad_lastname_attr";

const fields: { key: ADKey; label: string; placeholder: string; hint?: string }[] = [
  { key: "ad_url", label: "URL", placeholder: "ldaps://ad.exemple.com:636" },
  { key: "ad_bind_dn", label: "Bind DN", placeholder: "CN=svc,OU=Service,DC=exemple,DC=com" },
  { key: "ad_base_dn", label: "Base DN", placeholder: "OU=Users,DC=exemple,DC=com" },
  { key: "ad_filter", label: "Filtre", placeholder: "(objectClass=user)" },
  { key: "ad_attribute", label: "Attribut → valeur", placeholder: "sAMAccountName", hint: "Champ AD utilisé comme identifiant" },
  { key: "ad_firstname_attr", label: "Attribut prénom", placeholder: "givenName" },
  { key: "ad_lastname_attr", label: "Attribut nom", placeholder: "sn" },
];

const empty: Record<ADKey, string> = {
  ad_url: "",
  ad_bind_dn: "",
  ad_base_dn: "",
  ad_filter: "",
  ad_attribute: "",
  ad_firstname_attr: "",
  ad_lastname_attr: "",
};

export default function ActiveDirectory() {
  const toast = useToast();
  const [cfg, setCfg] = useState<Record<ADKey, string> | null>(null);
  const [password, setPassword] = useState("");
  const [passwordSet, setPasswordSet] = useState(false);
  const [type, setType] = useState<IdentifierType>("AD");
  const [testing, setTesting] = useState(false);
  const [importing, setImporting] = useState(false);
  const [test, setTest] = useState<ADTestResult | null>(null);
  const [summary, setSummary] = useState<ImportSummary | null>(null);

  useEffect(() => {
    api
      .getSettings()
      .then((s: Settings) => {
        const next = { ...empty };
        for (const k of Object.keys(empty) as ADKey[]) next[k] = s[k] ?? "";
        setCfg(next);
        setPasswordSet(s.ad_bind_password === "********");
      })
      .catch((err) => toast.error(err instanceof HttpError ? err.message : "Chargement impossible"));
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, []);

  function set(key: ADKey, value: string) {
    setCfg((c) => (c ? { ...c, [key]: value } : c));
  }

  function payload(): ADImportConfig {
    const c = cfg ?? empty;
    return {
      url: c.ad_url,
      bindDn: c.ad_bind_dn,
      bindPassword: password,
      baseDn: c.ad_base_dn,
      filter: c.ad_filter,
      attribute: c.ad_attribute,
      firstNameAttr: c.ad_firstname_attr,
      lastNameAttr: c.ad_lastname_attr,
    };
  }

  async function runTest() {
    setTesting(true);
    setTest(null);
    try {
      setTest(await api.adTest(payload()));
      toast.ok("Connexion AD réussie");
    } catch (err) {
      toast.error(err instanceof HttpError ? err.message : "Test AD échoué");
    } finally {
      setTesting(false);
    }
  }

  async function runImport() {
    setImporting(true);
    setSummary(null);
    try {
      const s = await api.adImport(payload(), type);
      setSummary(s);
      toast.ok(`Import : ${s.imported} ajouté(s), ${s.skipped} ignoré(s) sur ${s.total}`);
    } catch (err) {
      toast.error(err instanceof HttpError ? err.message : "Import AD échoué");
    } finally {
      setImporting(false);
    }
  }

  if (!cfg) return <Spinner label="Chargement…" />;

  return (
    <div className="form">
      <p className="muted">
        Renseignez la connexion, <strong>prévisualisez</strong> avec « Tester », puis importez. Rien
        n'est enregistré — la configuration sert le temps de l'import. L'attribut choisi devient la
        valeur de l'identifiant (type AD), avec prénom/nom si l'association est activée ; doublons et
        valeurs exclues sont ignorés.
      </p>

      <div className="field-row">
        {fields.slice(0, 1).map((f) => (
          <label className="field" key={f.key}>
            <span>{f.label}</span>
            <input className="mono" value={cfg[f.key]} onChange={(e) => set(f.key, e.target.value)} placeholder={f.placeholder} />
            {f.hint && <small>{f.hint}</small>}
          </label>
        ))}
        {fields.slice(2, 3).map((f) => (
          <label className="field" key={f.key}>
            <span>{f.label}</span>
            <input className="mono" value={cfg[f.key]} onChange={(e) => set(f.key, e.target.value)} placeholder={f.placeholder} />
            {f.hint && <small>{f.hint}</small>}
          </label>
        ))}
      </div>
      <div className="field-row">
        <label className="field">
          <span>Bind DN</span>
          <input className="mono" value={cfg.ad_bind_dn} onChange={(e) => set("ad_bind_dn", e.target.value)} placeholder="CN=svc,OU=Service,DC=exemple,DC=com" />
        </label>
        <label className="field">
          <span>Mot de passe du compte de service</span>
          <input
            type="password"
            value={password}
            onChange={(e) => setPassword(e.target.value)}
            placeholder={passwordSet ? "•••••••• (config enregistrée si laissé vide)" : "mot de passe du bind"}
          />
        </label>
      </div>
      <div className="field-row">
        {fields.slice(3, 5).map((f) => (
          <label className="field" key={f.key}>
            <span>{f.label}</span>
            <input className="mono" value={cfg[f.key]} onChange={(e) => set(f.key, e.target.value)} placeholder={f.placeholder} />
            {f.hint && <small>{f.hint}</small>}
          </label>
        ))}
      </div>
      <div className="field-row">
        {fields.slice(5).map((f) => (
          <label className="field" key={f.key}>
            <span>{f.label}</span>
            <input className="mono" value={cfg[f.key]} onChange={(e) => set(f.key, e.target.value)} placeholder={f.placeholder} />
            {f.hint && <small>{f.hint}</small>}
          </label>
        ))}
      </div>

      <div className="field-row">
        <label className="field">
          <span>Type des identifiants importés</span>
          <select value={type} onChange={(e) => setType(e.target.value as IdentifierType)}>
            {importTypes.map((t) => (
              <option key={t.value} value={t.value}>
                {t.label}
              </option>
            ))}
          </select>
        </label>
        <div className="field" />
      </div>

      <div className="btn-row">
        <button className="btn btn-ghost" onClick={runTest} disabled={testing} type="button">
          {testing ? <Loader2 className="spin" size={18} /> : <Plug size={18} />} Tester / prévisualiser
        </button>
        <button className="btn btn-primary" onClick={runImport} disabled={importing} type="button">
          {importing ? <Loader2 className="spin" size={18} /> : <DownloadCloud size={18} />} Lancer l'import
        </button>
      </div>

      {test && (
        <div className="ad-test">
          <p className="inline-ok">{test.found} entrée(s) trouvée(s). Aperçu :</p>
          <ul className="recent">
            {test.sample.map((s, i) => (
              <li key={i}>
                <code className="mono">{s.value}</code>
                {(s.firstName || s.lastName) && (
                  <span className="muted">{[s.firstName, s.lastName].filter(Boolean).join(" ")}</span>
                )}
              </li>
            ))}
          </ul>
        </div>
      )}

      {summary && (
        <div className="ad-test">
          <p className="inline-ok">
            Import terminé : {summary.imported} ajouté(s), {summary.skipped} ignoré(s) sur {summary.total}.
          </p>
        </div>
      )}
    </div>
  );
}
