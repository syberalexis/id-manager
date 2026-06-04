import { useEffect, useMemo, useState } from "react";
import { Link } from "react-router-dom";
import { RefreshCw, Search, Trash2, Copy, Check, List, Sparkles } from "lucide-react";
import { api, HttpError } from "../api";
import type { Identifier, IdentifierType } from "../types";
import { useToast } from "../toast";
import { useAuth } from "../auth";
import { copy, formatDate, typeLabels } from "../util";
import { PageHeader, Spinner, Empty, Badge } from "../components/ui";

const filters: { value: IdentifierType | "ALL"; label: string }[] = [
  { value: "ALL", label: "Tous" },
  { value: "NAME_BASED", label: "Nom / prénom" },
  { value: "RANDOM_PATTERN", label: "Aléatoire" },
  { value: "MANUAL", label: "Manuel" },
];

export default function Identifiers() {
  const toast = useToast();
  const { me, isAdmin } = useAuth();
  const assoc = !!me?.associationEnabled;
  const [items, setItems] = useState<Identifier[] | null>(null);
  const [query, setQuery] = useState("");
  const [filter, setFilter] = useState<IdentifierType | "ALL">("ALL");
  const [copiedId, setCopiedId] = useState<number | null>(null);

  async function load() {
    try {
      setItems(await api.listIdentifiers());
    } catch (err) {
      toast.error(err instanceof HttpError ? err.message : "Chargement impossible");
      setItems([]);
    }
  }

  useEffect(() => {
    load();
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, []);

  const shown = useMemo(() => {
    const q = query.trim().toLowerCase();
    return (items ?? [])
      .filter((i) => filter === "ALL" || i.type === filter)
      .filter((i) => !q || i.value.toLowerCase().includes(q))
      .sort((a, b) => b.id - a.id);
  }, [items, query, filter]);

  async function remove(id: number, value: string) {
    try {
      await api.deleteIdentifier(id);
      setItems((prev) => (prev ?? []).filter((i) => i.id !== id));
      toast.ok(`Supprimé : ${value}`);
    } catch (err) {
      toast.error(err instanceof HttpError ? err.message : "Suppression impossible");
    }
  }

  async function onCopy(id: number, value: string) {
    await copy(value);
    setCopiedId(id);
    setTimeout(() => setCopiedId(null), 1500);
  }

  return (
    <>
      <PageHeader
        title="Identifiants"
        subtitle={items ? `${items.length} enregistré${items.length > 1 ? "s" : ""}` : undefined}
        actions={
          <button className="btn btn-ghost" onClick={load} type="button">
            <RefreshCw size={16} /> Rafraîchir
          </button>
        }
      />

      <div className="toolbar">
        <div className="search">
          <Search size={16} />
          <input value={query} onChange={(e) => setQuery(e.target.value)} placeholder="Rechercher une valeur…" />
        </div>
        <div className="seg seg-sm">
          {filters.map((f) => (
            <button
              key={f.value}
              type="button"
              className={`seg-btn${filter === f.value ? " active" : ""}`}
              onClick={() => setFilter(f.value)}
            >
              {f.label}
            </button>
          ))}
        </div>
      </div>

      <section className="card no-pad">
        {!items ? (
          <div className="pad">
            <Spinner label="Chargement…" />
          </div>
        ) : shown.length === 0 ? (
          <Empty icon={<List size={32} />}>
            {items.length === 0 ? (
              <>
                Aucun identifiant.{" "}
                <Link to="/generate" className="link-inline">
                  <Sparkles size={14} /> en générer un
                </Link>
              </>
            ) : (
              "Aucun résultat pour ces filtres."
            )}
          </Empty>
        ) : (
          <table className="table">
            <thead>
              <tr>
                <th>#</th>
                <th>Valeur</th>
                <th>Type</th>
                {assoc && <th>Associé</th>}
                <th>Créé le</th>
                <th />
              </tr>
            </thead>
            <tbody>
              {shown.map((i) => (
                <tr key={i.id}>
                  <td className="muted">{i.id}</td>
                  <td>
                    <code className="mono">{i.value}</code>
                  </td>
                  <td>
                    <Badge kind={i.type.toLowerCase()}>{typeLabels[i.type]}</Badge>
                  </td>
                  {assoc && (
                    <td className="muted">
                      {[i.associatedFirstName, i.associatedLastName].filter(Boolean).join(" ") || "—"}
                    </td>
                  )}
                  <td className="muted">{formatDate(i.createdAt)}</td>
                  <td className="row-actions">
                    <button className="icon-btn" title="Copier" onClick={() => onCopy(i.id, i.value)}>
                      {copiedId === i.id ? <Check size={16} /> : <Copy size={16} />}
                    </button>
                    {isAdmin && (
                      <button className="icon-btn danger" title="Supprimer" onClick={() => remove(i.id, i.value)}>
                        <Trash2 size={16} />
                      </button>
                    )}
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
