import { useEffect, useMemo, useState } from "react";
import { Link } from "react-router-dom";
import { Sparkles, PlusCircle, ShieldBan, Hash, Clock, ArrowRight } from "lucide-react";
import { api } from "../api";
import type { BlockedPattern, Identifier } from "../types";
import { formatDate, typeLabels } from "../util";
import { PageHeader, Spinner, Badge } from "../components/ui";
import { useAuth } from "../auth";

export default function Dashboard() {
  const { isAdmin, can } = useAuth();
  const canGenerate = can("operator");
  const [identifiers, setIdentifiers] = useState<Identifier[] | null>(null);
  const [blocked, setBlocked] = useState<BlockedPattern[] | null>(null);

  useEffect(() => {
    api.listIdentifiers().then(setIdentifiers).catch(() => setIdentifiers([]));
    api.listBlocklist().then(setBlocked).catch(() => setBlocked([]));
  }, []);

  const recent = useMemo(
    () => [...(identifiers ?? [])].sort((a, b) => b.id - a.id).slice(0, 6),
    [identifiers],
  );

  if (!identifiers || !blocked) return <Spinner label="Chargement…" />;

  return (
    <>
      <PageHeader title="Tableau de bord" subtitle="Vue d'ensemble du parc d'identifiants." />

      <div className="stat-grid">
        <StatCard icon={<Hash size={20} />} value={identifiers.length} label="Identifiants" tone="accent" />
        <StatCard icon={<ShieldBan size={20} />} value={blocked.length} label="Exclusions" tone="red" />
      </div>

      <div className="grid-2">
        <section className="card">
          <div className="card-head">
            <h2>Activité récente</h2>
            <Link to="/identifiers" className="link-more">
              Tout voir <ArrowRight size={15} />
            </Link>
          </div>
          {recent.length === 0 ? (
            <p className="muted">Aucun identifiant pour l'instant.</p>
          ) : (
            <ul className="recent">
              {recent.map((i) => (
                <li key={i.id}>
                  <code className="mono">{i.value}</code>
                  <Badge kind={i.type.toLowerCase()}>{typeLabels[i.type]}</Badge>
                  <span className="recent-time">
                    <Clock size={13} /> {formatDate(i.createdAt)}
                  </span>
                </li>
              ))}
            </ul>
          )}
        </section>

        <section className="card actions-card">
          <div className="card-head">
            <h2>Actions rapides</h2>
          </div>
          {canGenerate && (
            <>
              <Link to="/generate" className="quick quick-accent">
                <Sparkles size={20} />
                <div>
                  <strong>Générer un identifiant</strong>
                  <span>Depuis un nom ou une regex</span>
                </div>
                <ArrowRight size={18} />
              </Link>
              <Link to="/add" className="quick">
                <PlusCircle size={20} />
                <div>
                  <strong>Ajouter manuellement</strong>
                  <span>Réserver une valeur existante</span>
                </div>
                <ArrowRight size={18} />
              </Link>
            </>
          )}
          <Link to="/identifiers" className="quick">
            <Hash size={20} />
            <div>
              <strong>Voir les identifiants</strong>
              <span>Liste complète et recherche</span>
            </div>
            <ArrowRight size={18} />
          </Link>
          <Link to="/blocklist" className="quick">
            <ShieldBan size={20} />
            <div>
              <strong>{isAdmin ? "Gérer les exclusions" : "Voir les exclusions"}</strong>
              <span>Regex interdites</span>
            </div>
            <ArrowRight size={18} />
          </Link>
        </section>
      </div>
    </>
  );
}

function StatCard({
  icon,
  value,
  label,
  tone,
}: {
  icon: React.ReactNode;
  value: number;
  label: string;
  tone: string;
}) {
  return (
    <div className={`stat-card tone-${tone}`}>
      <span className="stat-icon">{icon}</span>
      <span className="stat-value">{value}</span>
      <span className="stat-label">{label}</span>
    </div>
  );
}
