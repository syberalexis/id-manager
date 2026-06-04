import { NavLink, Outlet } from "react-router-dom";
import {
  VenetianMask,
  LayoutDashboard,
  Sparkles,
  PlusCircle,
  List,
  ShieldBan,
  Users,
  Terminal,
  DownloadCloud,
  Settings as SettingsIcon,
  LogOut,
  ShieldCheck,
  Eye,
} from "lucide-react";
import { useAuth } from "../auth";
import type { Role } from "../types";

interface NavItem {
  to: string;
  label: string;
  icon: typeof List;
  end?: boolean;
  min?: Role; // minimum role to see the entry (default: any authenticated user)
}

const nav: NavItem[] = [
  { to: "/", label: "Tableau de bord", icon: LayoutDashboard, end: true },
  { to: "/generate", label: "Générer", icon: Sparkles, min: "operator" },
  { to: "/add", label: "Ajouter", icon: PlusCircle, min: "operator" },
  { to: "/identifiers", label: "Identifiants", icon: List },
  { to: "/blocklist", label: "Exclusions", icon: ShieldBan },
  { to: "/import", label: "Import", icon: DownloadCloud, min: "admin" },
  { to: "/users", label: "Utilisateurs", icon: Users, min: "admin" },
  { to: "/tokens", label: "Tokens API", icon: Terminal, min: "admin" },
  { to: "/settings", label: "Paramètres", icon: SettingsIcon, min: "admin" },
];

export default function Layout() {
  const { me, logout, can } = useAuth();
  const items = nav.filter((n) => !n.min || can(n.min));

  return (
    <div className="shell">
      <aside className="sidebar">
        <div className="brand">
          <span className="brand-mark">
            <VenetianMask size={22} />
          </span>
          <span className="brand-name">
            id<span className="brand-accent">manager</span>
          </span>
        </div>
        <nav className="nav">
          {items.map(({ to, label, icon: Icon, end }) => (
            <NavLink key={to} to={to} end={end} className="nav-link">
              <Icon size={18} />
              <span>{label}</span>
            </NavLink>
          ))}
        </nav>
        <div className="sidebar-user">
          <div className="user-row">
            <span className={`role-chip role-${me?.role}`}>
              {me?.role === "admin" ? <ShieldCheck size={13} /> : <Eye size={13} />}
              {me?.role}
            </span>
          </div>
          <div className="user-email" title={me?.subject}>
            {me?.subject}
          </div>
          <button className="btn btn-ghost btn-sm" onClick={logout} type="button">
            <LogOut size={15} /> Déconnexion
          </button>
        </div>
      </aside>
      <main className="content">
        <Outlet />
      </main>
    </div>
  );
}
