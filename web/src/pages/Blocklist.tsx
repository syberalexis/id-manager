import { useEffect, useState } from "react";
import { ShieldBan, Plus, Trash2, RefreshCw } from "lucide-react";
import { api, HttpError } from "../api";
import type { BlockedPattern } from "../types";
import { useToast } from "../toast";
import { useAuth } from "../auth";
import { formatDate } from "../util";
import { PageHeader, Spinner, Empty } from "../components/ui";

export default function Blocklist() {
  const toast = useToast();
  const { isAdmin } = useAuth();
  const [items, setItems] = useState<BlockedPattern[] | null>(null);
  const [pattern, setPattern] = useState("");
  const [busy, setBusy] = useState(false);

  async function load() {
    try {
      setItems(await api.listBlocklist());
    } catch (err) {
      toast.error(err instanceof HttpError ? err.message : "Chargement impossible");
      setItems([]);
    }
  }

  useEffect(() => {
    load();
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, []);

  async function submit(e: React.FormEvent) {
    e.preventDefault();
    if (!pattern.trim()) return;
    setBusy(true);
    try {
      const created = await api.addBlocked(pattern.trim());
      setItems((prev) => [...(prev ?? []), created]);
      setPattern("");
      toast.ok(`Exclusion ajoutée : ${created.pattern}`);
    } catch (err) {
      toast.error(err instanceof HttpError ? err.message : "Échec de l'ajout");
    } finally {
      setBusy(false);
    }
  }

  async function remove(id: number, p: string) {
    try {
      await api.deleteBlocked(id);
      setItems((prev) => (prev ?? []).filter((b) => b.id !== id));
      toast.ok(`Supprimé : ${p}`);
    } catch (err) {
      toast.error(err instanceof HttpError ? err.message : "Suppression impossible");
    }
  }

  return (
    <>
      <PageHeader
        title="Exclusions"
        subtitle="Regex interdites. Un identifiant est bloqué si la regex est trouvée dedans (insensible à la casse)."
        actions={
          <button className="btn btn-ghost" onClick={load} type="button">
            <RefreshCw size={16} /> Rafraîchir
          </button>
        }
      />

      {isAdmin && (
        <section className="card narrow">
          <form onSubmit={submit} className="form-inline">
            <div className="search grow">
              <ShieldBan size={16} />
              <input
                className="mono"
                value={pattern}
                onChange={(e) => setPattern(e.target.value)}
                placeholder="sex|666"
              />
            </div>
            <button className="btn btn-primary" type="submit" disabled={busy || !pattern.trim()}>
              <Plus size={18} /> Ajouter
            </button>
          </form>
          <small className="hint">
            Ex. <code>sex</code> bloque <code>sex666</code>, <code>SexY</code> ; <code>^sex666$</code> bloque
            uniquement <code>sex666</code>.
          </small>
        </section>
      )}

      <section className="card no-pad">
        {!items ? (
          <div className="pad">
            <Spinner label="Chargement…" />
          </div>
        ) : items.length === 0 ? (
          <Empty icon={<ShieldBan size={32} />}>Aucune exclusion configurée.</Empty>
        ) : (
          <table className="table">
            <thead>
              <tr>
                <th>#</th>
                <th>Regex</th>
                <th>Créé le</th>
                {isAdmin && <th />}
              </tr>
            </thead>
            <tbody>
              {items.map((b) => (
                <tr key={b.id}>
                  <td className="muted">{b.id}</td>
                  <td>
                    <code className="mono">{b.pattern}</code>
                  </td>
                  <td className="muted">{formatDate(b.createdAt)}</td>
                  {isAdmin && (
                    <td className="row-actions">
                      <button className="icon-btn danger" title="Supprimer" onClick={() => remove(b.id, b.pattern)}>
                        <Trash2 size={16} />
                      </button>
                    </td>
                  )}
                </tr>
              ))}
            </tbody>
          </table>
        )}
      </section>
    </>
  );
}
