import { useEffect, useState } from "react";
import { UserPlus, Trash2, Pencil, ShieldCheck, Eye, Wand2, X } from "lucide-react";
import { api, HttpError } from "../api";
import type { Role, User } from "../types";
import { useToast } from "../toast";
import { useAuth } from "../auth";
import { formatDate } from "../util";
import { PageHeader, Spinner, Empty, Badge } from "../components/ui";

const roleOptions: { value: Role; label: string }[] = [
  { value: "reader", label: "reader — lecture seule" },
  { value: "operator", label: "operator — génère des identifiants" },
  { value: "admin", label: "admin — accès complet" },
];

const roleBadge: Record<Role, string> = { admin: "name_based", operator: "ad", reader: "manual" };

function RoleIcon({ role }: { role: Role }) {
  if (role === "admin") return <ShieldCheck size={13} />;
  if (role === "operator") return <Wand2 size={13} />;
  return <Eye size={13} />;
}

export default function Users() {
  const toast = useToast();
  const { me } = useAuth();
  const [users, setUsers] = useState<User[] | null>(null);
  const [email, setEmail] = useState("");
  const [password, setPassword] = useState("");
  const [role, setRole] = useState<Role>("reader");
  const [busy, setBusy] = useState(false);
  const [editing, setEditing] = useState<User | null>(null);

  async function load() {
    try {
      setUsers(await api.listUsers());
    } catch (err) {
      toast.error(err instanceof HttpError ? err.message : "Chargement impossible");
      setUsers([]);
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
      const created = await api.createUser(email, password, role);
      setUsers((prev) => [...(prev ?? []), created]);
      setEmail("");
      setPassword("");
      toast.ok(`Compte créé : ${created.email}`);
    } catch (err) {
      toast.error(err instanceof HttpError ? err.message : "Création impossible");
    } finally {
      setBusy(false);
    }
  }

  async function remove(u: User) {
    try {
      await api.deleteUser(u.id);
      setUsers((prev) => (prev ?? []).filter((x) => x.id !== u.id));
      toast.ok(`Supprimé : ${u.email}`);
    } catch (err) {
      toast.error(err instanceof HttpError ? err.message : "Suppression impossible");
    }
  }

  function onSaved(updated: User) {
    setUsers((prev) => (prev ?? []).map((u) => (u.id === updated.id ? updated : u)));
    setEditing(null);
  }

  return (
    <>
      <PageHeader title="Utilisateurs" subtitle="Comptes de connexion (email + mot de passe)." />

      <section className="card narrow">
        <form onSubmit={submit} className="form">
          <div className="field-row">
            <label className="field">
              <span>Email</span>
              <input type="email" value={email} onChange={(e) => setEmail(e.target.value)} placeholder="vous@exemple.com" required />
            </label>
            <label className="field">
              <span>Mot de passe</span>
              <input type="password" value={password} onChange={(e) => setPassword(e.target.value)} placeholder="8 caractères min." required />
            </label>
          </div>
          <label className="field">
            <span>Rôle</span>
            <select value={role} onChange={(e) => setRole(e.target.value as Role)}>
              {roleOptions.map((o) => (
                <option key={o.value} value={o.value}>
                  {o.label}
                </option>
              ))}
            </select>
          </label>
          <button className="btn btn-primary" type="submit" disabled={busy}>
            <UserPlus size={18} /> Créer le compte
          </button>
        </form>
      </section>

      <section className="card no-pad">
        {!users ? (
          <div className="pad">
            <Spinner label="Chargement…" />
          </div>
        ) : users.length === 0 ? (
          <Empty>Aucun utilisateur.</Empty>
        ) : (
          <table className="table">
            <thead>
              <tr>
                <th>#</th>
                <th>Email</th>
                <th>Rôle</th>
                <th>Créé le</th>
                <th />
              </tr>
            </thead>
            <tbody>
              {[...users].sort((a, b) => a.id - b.id).map((u) => (
                <tr key={u.id}>
                  <td className="muted">{u.id}</td>
                  <td>{u.email}</td>
                  <td>
                    <Badge kind={roleBadge[u.role]}>
                      <RoleIcon role={u.role} /> {u.role}
                    </Badge>
                  </td>
                  <td className="muted">{formatDate(u.createdAt)}</td>
                  <td className="row-actions">
                    <button className="icon-btn" title="Éditer" onClick={() => setEditing(u)}>
                      <Pencil size={16} />
                    </button>
                    <button
                      className="icon-btn danger"
                      title={u.email === me?.subject ? "Compte courant" : "Supprimer"}
                      disabled={u.email === me?.subject}
                      onClick={() => remove(u)}
                    >
                      <Trash2 size={16} />
                    </button>
                  </td>
                </tr>
              ))}
            </tbody>
          </table>
        )}
      </section>

      {editing && <EditUserModal user={editing} onClose={() => setEditing(null)} onSaved={onSaved} />}
    </>
  );
}

function EditUserModal({
  user,
  onClose,
  onSaved,
}: {
  user: User;
  onClose: () => void;
  onSaved: (u: User) => void;
}) {
  const toast = useToast();
  const [role, setRole] = useState<Role>(user.role);
  const [password, setPassword] = useState("");
  const [busy, setBusy] = useState(false);

  async function save(e: React.FormEvent) {
    e.preventDefault();
    const patch: { role?: Role; password?: string } = {};
    if (role !== user.role) patch.role = role;
    if (password) patch.password = password;
    if (!patch.role && !patch.password) {
      onClose();
      return;
    }
    setBusy(true);
    try {
      const updated = await api.updateUser(user.id, patch);
      onSaved(updated);
      toast.ok(`Mis à jour : ${updated.email}`);
    } catch (err) {
      toast.error(err instanceof HttpError ? err.message : "Mise à jour impossible");
    } finally {
      setBusy(false);
    }
  }

  return (
    <div className="modal-backdrop" onClick={onClose}>
      <div className="modal" onClick={(e) => e.stopPropagation()}>
        <div className="modal-head">
          <h2>Éditer {user.email}</h2>
          <button className="icon-btn" onClick={onClose} aria-label="Fermer">
            <X size={16} />
          </button>
        </div>
        <form onSubmit={save} className="form">
          <label className="field">
            <span>Rôle</span>
            <select value={role} onChange={(e) => setRole(e.target.value as Role)}>
              {roleOptions.map((o) => (
                <option key={o.value} value={o.value}>
                  {o.label}
                </option>
              ))}
            </select>
          </label>
          <label className="field">
            <span>Nouveau mot de passe</span>
            <input type="password" value={password} onChange={(e) => setPassword(e.target.value)} placeholder="laisser vide pour ne pas changer" />
          </label>
          <div className="btn-row">
            <button className="btn btn-primary" type="submit" disabled={busy}>
              Enregistrer
            </button>
            <button className="btn btn-ghost" type="button" onClick={onClose}>
              Annuler
            </button>
          </div>
        </form>
      </div>
    </div>
  );
}
