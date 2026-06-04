import { useEffect, useState } from "react";
import { VenetianMask, LogIn, Loader2 } from "lucide-react";
import { useAuth } from "../auth";
import { api, HttpError } from "../api";

export default function Login() {
  const { login } = useAuth();
  const [email, setEmail] = useState("");
  const [password, setPassword] = useState("");
  const [error, setError] = useState<string | null>(null);
  const [busy, setBusy] = useState(false);
  // When an external directory login is active, the identifier may be a plain username.
  const [ldapEnabled, setLdapEnabled] = useState(false);

  useEffect(() => {
    api
      .authConfig()
      .then((c) => setLdapEnabled(c.ldapLoginEnabled))
      .catch(() => setLdapEnabled(false));
  }, []);

  async function submit(e: React.FormEvent) {
    e.preventDefault();
    setBusy(true);
    setError(null);
    try {
      await login(email, password);
    } catch (err) {
      setError(err instanceof HttpError ? err.message : "Connexion impossible");
      setBusy(false);
    }
  }

  return (
    <div className="login-shell">
      <div className="login-card">
        <div className="login-brand">
          <span className="brand-mark">
            <VenetianMask size={24} />
          </span>
          <span className="brand-name">
            id<span className="brand-accent">manager</span>
          </span>
        </div>
        <p className="login-lead">Connectez-vous pour continuer.</p>
        <form onSubmit={submit} className="form">
          <label className="field">
            <span>{ldapEnabled ? "Email ou identifiant" : "Email"}</span>
            <input
              type={ldapEnabled ? "text" : "email"}
              value={email}
              onChange={(e) => setEmail(e.target.value)}
              placeholder={ldapEnabled ? "vous@exemple.com ou jdupont" : "vous@exemple.com"}
              autoComplete="username"
              autoFocus
              required
            />
          </label>
          <label className="field">
            <span>Mot de passe</span>
            <input
              type="password"
              value={password}
              onChange={(e) => setPassword(e.target.value)}
              placeholder="••••••••"
              required
            />
          </label>
          {error && <div className="login-error">{error}</div>}
          <button className="btn btn-primary" type="submit" disabled={busy}>
            {busy ? <Loader2 className="spin" size={18} /> : <LogIn size={18} />}
            {busy ? "Connexion…" : "Se connecter"}
          </button>
        </form>
      </div>
    </div>
  );
}
