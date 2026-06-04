import { useMemo, useState } from "react";
import { Sparkles, User, Regex, Copy, Check, Wand2 } from "lucide-react";
import { api, HttpError } from "../api";
import type { GenerateRequest, Identifier } from "../types";
import { useToast } from "../toast";
import { useAuth } from "../auth";
import { copy, typeLabels } from "../util";
import { PageHeader, Badge } from "../components/ui";

type Mode = "NAME_BASED" | "RANDOM_PATTERN";

// Mirrors the server name-pattern preview: \1{n}=firstName letters, \2{n}=lastName letters.
function previewName(pattern: string, first: string, last: string): string {
  const norm = (s: string) =>
    s
      .normalize("NFD")
      .replace(/\p{M}+/gu, "")
      .toLowerCase()
      .replace(/[^a-z0-9]/g, "");
  const f = norm(first);
  const l = norm(last);
  return pattern.replace(/\\([12])(\{(\d+)\})?/g, (_, g, _b, n) => {
    const src = g === "1" ? f : l;
    const k = n ? Math.min(parseInt(n, 10), src.length) : src.length;
    return src.slice(0, k);
  });
}

export default function Generate() {
  const toast = useToast();
  const { me } = useAuth();
  const assoc = !!me?.associationEnabled;
  const [mode, setMode] = useState<Mode>("NAME_BASED");
  const [firstName, setFirstName] = useState("");
  const [lastName, setLastName] = useState("");
  const [namePattern, setNamePattern] = useState("\\1{3}\\2{3}");
  const [regex, setRegex] = useState("[a-z]{3}[0-9]{3}");
  const [result, setResult] = useState<Identifier | null>(null);
  const [busy, setBusy] = useState(false);
  const [copied, setCopied] = useState(false);

  const preview = useMemo(
    () => previewName(namePattern, firstName || "prénom", lastName || "nom"),
    [namePattern, firstName, lastName],
  );

  async function submit(e: React.FormEvent) {
    e.preventDefault();
    setBusy(true);
    setResult(null);
    const body: GenerateRequest =
      mode === "NAME_BASED"
        ? { type: "NAME_BASED", firstName, lastName, pattern: namePattern }
        : {
            type: "RANDOM_PATTERN",
            pattern: regex,
            firstName: assoc ? firstName : undefined,
            lastName: assoc ? lastName : undefined,
          };
    try {
      const created = await api.generate(body);
      setResult(created);
      toast.ok(`Identifiant généré : ${created.value}`);
    } catch (err) {
      toast.error(err instanceof HttpError ? err.message : "Échec de la génération");
    } finally {
      setBusy(false);
    }
  }

  async function onCopy(value: string) {
    await copy(value);
    setCopied(true);
    setTimeout(() => setCopied(false), 1500);
  }

  return (
    <>
      <PageHeader title="Générer un identifiant" subtitle="À partir d'un nom ou d'une expression régulière." />

      <div className="grid-2">
        <section className="card">
          <div className="seg">
            <button className={`seg-btn${mode === "NAME_BASED" ? " active" : ""}`} onClick={() => setMode("NAME_BASED")} type="button">
              <User size={16} /> Patronymique
            </button>
            <button className={`seg-btn${mode === "RANDOM_PATTERN" ? " active" : ""}`} onClick={() => setMode("RANDOM_PATTERN")} type="button">
              <Regex size={16} /> Aléatoire (regex)
            </button>
          </div>

          <form onSubmit={submit} className="form">
            {mode === "NAME_BASED" ? (
              <>
                <div className="field-row">
                  <label className="field">
                    <span>Prénom</span>
                    <input value={firstName} onChange={(e) => setFirstName(e.target.value)} placeholder="Jean" />
                  </label>
                  <label className="field">
                    <span>Nom</span>
                    <input value={lastName} onChange={(e) => setLastName(e.target.value)} placeholder="Dupont" />
                  </label>
                </div>
                <label className="field">
                  <span>Pattern</span>
                  <input className="mono" value={namePattern} onChange={(e) => setNamePattern(e.target.value)} />
                  <small>
                    <code>\1</code> = prénom, <code>\2</code> = nom, <code>{"{n}"}</code> = n lettres. Ex.{" "}
                    <code>\1{"{3}"}\2{"{3}"}</code>
                  </small>
                </label>
                <div className="preview">
                  <span className="preview-label">Aperçu</span>
                  <code className="mono">{preview || "…"}</code>
                </div>
              </>
            ) : (
              <>
                <label className="field">
                  <span>Pattern (regex)</span>
                  <input className="mono" value={regex} onChange={(e) => setRegex(e.target.value)} />
                  <small>
                    Ex. <code>[a-z]{"{3}"}[0-9]{"{3}"}</code> → <code>kqf729</code>
                  </small>
                </label>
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
              </>
            )}

            <button
              className="btn btn-primary"
              type="submit"
              disabled={busy || (assoc && mode === "RANDOM_PATTERN" && (!firstName.trim() || !lastName.trim()))}
            >
              {busy ? <Wand2 className="spin" size={18} /> : <Sparkles size={18} />}
              {busy ? "Génération…" : "Générer"}
            </button>
          </form>
        </section>

        <section className="card result-card">
          <div className="card-head">
            <h2>Résultat</h2>
          </div>
          {result ? (
            <div className="result">
              <Badge kind={result.type.toLowerCase()}>{typeLabels[result.type]}</Badge>
              <div className="result-value">
                <code className="mono">{result.value}</code>
                <button className="icon-btn" onClick={() => onCopy(result.value)} title="Copier">
                  {copied ? <Check size={18} /> : <Copy size={18} />}
                </button>
              </div>
              <p className="muted">Enregistré avec l'identifiant #{result.id}.</p>
            </div>
          ) : (
            <div className="result-placeholder">
              <Sparkles size={28} />
              <p>L'identifiant généré apparaîtra ici.</p>
            </div>
          )}
        </section>
      </div>
    </>
  );
}
