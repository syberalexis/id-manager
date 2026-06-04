import { useState } from "react";
import { PlusCircle, Check } from "lucide-react";
import { api, HttpError } from "../api";
import type { IdentifierType } from "../types";
import { useToast } from "../toast";
import { useAuth } from "../auth";
import { PageHeader } from "../components/ui";

// Types a human may declare when registering a value by hand (AD is reserved for imports).
const manualTypes: { value: IdentifierType; label: string }[] = [
  { value: "MANUAL", label: "Manuel" },
  { value: "NAME_BASED", label: "Patronymique" },
  { value: "RANDOM_PATTERN", label: "Aléatoire" },
];

export default function Add() {
  const toast = useToast();
  const { me } = useAuth();
  const assoc = !!me?.associationEnabled;
  const [value, setValue] = useState("");
  const [type, setType] = useState<IdentifierType>("MANUAL");
  const [firstName, setFirstName] = useState("");
  const [lastName, setLastName] = useState("");
  const [busy, setBusy] = useState(false);
  const [last, setLast] = useState<string | null>(null);

  async function submit(e: React.FormEvent) {
    e.preventDefault();
    if (!value.trim()) return;
    setBusy(true);
    try {
      const created = await api.addIdentifier(
        value.trim(),
        type,
        assoc ? firstName : undefined,
        assoc ? lastName : undefined,
      );
      setLast(created.value);
      setValue("");
      setFirstName("");
      setLastName("");
      toast.ok(`Ajouté : ${created.value}`);
    } catch (err) {
      toast.error(err instanceof HttpError ? err.message : "Échec de l'ajout");
    } finally {
      setBusy(false);
    }
  }

  return (
    <>
      <PageHeader
        title="Ajouter manuellement"
        subtitle="Réserve une valeur existante pour que la génération future l'évite."
      />
      <section className="card narrow">
        <form onSubmit={submit} className="form">
          <label className="field">
            <span>Valeur</span>
            <input className="mono" value={value} onChange={(e) => setValue(e.target.value)} placeholder="identifiant existant" autoFocus />
          </label>
          <div className="field">
            <span>Type de génération</span>
            <div className="seg seg-sm seg-fill">
              {manualTypes.map((t) => (
                <button
                  key={t.value}
                  type="button"
                  className={`seg-btn${type === t.value ? " active" : ""}`}
                  onClick={() => setType(t.value)}
                >
                  {t.label}
                </button>
              ))}
            </div>
            <small>Comment la valeur a été produite à l'origine.</small>
          </div>
          {assoc && (
            <div className="field-row">
              <label className="field">
                <span>Prénom associé</span>
                <input value={firstName} onChange={(e) => setFirstName(e.target.value)} placeholder="Jean" required />
              </label>
              <label className="field">
                <span>Nom associé</span>
                <input value={lastName} onChange={(e) => setLastName(e.target.value)} placeholder="Dupont" required />
              </label>
            </div>
          )}
          <button
            className="btn btn-primary"
            type="submit"
            disabled={busy || !value.trim() || (assoc && (!firstName.trim() || !lastName.trim()))}
          >
            <PlusCircle size={18} /> Ajouter
          </button>
        </form>
        {last && (
          <p className="inline-ok">
            <Check size={16} /> Dernier ajout : <code className="mono">{last}</code>
          </p>
        )}
      </section>
    </>
  );
}
