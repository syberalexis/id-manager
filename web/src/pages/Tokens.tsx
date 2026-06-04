import { useEffect, useState } from "react";
import { Plus, Trash2, Copy, Check, Terminal, AlertTriangle } from "lucide-react";
import { api, HttpError } from "../api";
import type { ApiToken, CreatedToken, Role } from "../types";
import { useToast } from "../toast";
import { copy, formatDate } from "../util";
import { PageHeader, Spinner, Empty, Badge } from "../components/ui";

export default function Tokens() {
  const toast = useToast();
  const [tokens, setTokens] = useState<ApiToken[] | null>(null);
  const [name, setName] = useState("");
  const [role, setRole] = useState<Role>("reader");
  const [busy, setBusy] = useState(false);
  const [fresh, setFresh] = useState<CreatedToken | null>(null);
  const [copied, setCopied] = useState(false);

  async function load() {
    try {
      setTokens(await api.listTokens());
    } catch (err) {
      toast.error(err instanceof HttpError ? err.message : "Chargement impossible");
      setTokens([]);
    }
  }

  useEffect(() => {
    load();
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, []);

  async function submit(e: React.FormEvent) {
    e.preventDefault();
    setBusy(true);
    try {
      const created = await api.createToken(name, role);
      setFresh(created);
      setTokens((prev) => [...(prev ?? []), created]);
      setName("");
      toast.ok(`Token créé : ${created.name}`);
    } catch (err) {
      toast.error(err instanceof HttpError ? err.message : "Création impossible");
    } finally {
      setBusy(false);
    }
  }

  async function remove(t: ApiToken) {
    try {
      await api.deleteToken(t.id);
      setTokens((prev) => (prev ?? []).filter((x) => x.id !== t.id));
      toast.ok(`Révoqué : ${t.name}`);
    } catch (err) {
      toast.error(err instanceof HttpError ? err.message : "Suppression impossible");
    }
  }

  async function onCopy(value: string) {
    await copy(value);
    setCopied(true);
    setTimeout(() => setCopied(false), 1500);
  }

  return (
    <>
      <PageHeader
        title="Tokens API"
        subtitle="Jetons Bearer pour les scripts. En-tête : Authorization: Bearer <token>."
      />

      {fresh && (
        <section className="card token-reveal">
          <div className="token-reveal-head">
            <AlertTriangle size={18} />
            <strong>Copiez ce token maintenant — il ne sera plus affiché.</strong>
          </div>
          <div className="result-value">
            <code className="mono">{fresh.token}</code>
            <button className="icon-btn" onClick={() => onCopy(fresh.token)} title="Copier">
              {copied ? <Check size={18} /> : <Copy size={18} />}
            </button>
          </div>
          <button className="btn btn-ghost btn-sm" onClick={() => setFresh(null)} type="button">
            J'ai copié
          </button>
        </section>
      )}

      <section className="card narrow">
        <form onSubmit={submit} className="form-inline">
          <div className="search grow">
            <Terminal size={16} />
            <input value={name} onChange={(e) => setName(e.target.value)} placeholder="nom du script (ex. ci-import)" required />
          </div>
          <select value={role} onChange={(e) => setRole(e.target.value as Role)} className="select-inline">
            <option value="reader">reader</option>
            <option value="operator">operator</option>
            <option value="admin">admin</option>
          </select>
          <button className="btn btn-primary" type="submit" disabled={busy || !name.trim()}>
            <Plus size={18} /> Créer
          </button>
        </form>
      </section>

      <section className="card no-pad">
        {!tokens ? (
          <div className="pad">
            <Spinner label="Chargement…" />
          </div>
        ) : tokens.length === 0 ? (
          <Empty icon={<Terminal size={32} />}>Aucun token.</Empty>
        ) : (
          <table className="table">
            <thead>
              <tr>
                <th>#</th>
                <th>Nom</th>
                <th>Rôle</th>
                <th>Créé le</th>
                <th>Dernier usage</th>
                <th />
              </tr>
            </thead>
            <tbody>
              {tokens.map((t) => (
                <tr key={t.id}>
                  <td className="muted">{t.id}</td>
                  <td>{t.name}</td>
                  <td>
                    <Badge kind={t.role === "admin" ? "name_based" : t.role === "operator" ? "ad" : "manual"}>{t.role}</Badge>
                  </td>
                  <td className="muted">{formatDate(t.createdAt)}</td>
                  <td className="muted">{t.lastUsedAt ? formatDate(t.lastUsedAt) : "—"}</td>
                  <td className="row-actions">
                    <button className="icon-btn danger" title="Révoquer" onClick={() => remove(t)}>
                      <Trash2 size={16} />
                    </button>
                  </td>
                </tr>
              ))}
            </tbody>
          </table>
        )}
      </section>
    </>
  );
}
