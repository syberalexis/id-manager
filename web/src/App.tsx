import { Routes, Route, Navigate } from "react-router-dom";
import { useAuth } from "./auth";
import type { Role } from "./types";
import Layout from "./components/Layout";
import { Spinner } from "./components/ui";
import Login from "./pages/Login";
import Dashboard from "./pages/Dashboard";
import Generate from "./pages/Generate";
import Add from "./pages/Add";
import Identifiers from "./pages/Identifiers";
import Blocklist from "./pages/Blocklist";
import Import from "./pages/Import";
import UsersPage from "./pages/Users";
import Tokens from "./pages/Tokens";
import SettingsPage from "./pages/Settings";

// RequireRole keeps users below the required role out of a page.
function RequireRole({ min, children }: { min: Role; children: React.ReactNode }) {
  const { can } = useAuth();
  return can(min) ? <>{children}</> : <Navigate to="/" replace />;
}

export default function App() {
  const { me, loading } = useAuth();

  if (loading) {
    return (
      <div className="boot">
        <Spinner label="Chargement…" />
      </div>
    );
  }

  if (!me) return <Login />;

  return (
    <Routes>
      <Route element={<Layout />}>
        <Route index element={<Dashboard />} />
        <Route path="identifiers" element={<Identifiers />} />
        <Route path="blocklist" element={<Blocklist />} />
        <Route path="generate" element={<RequireRole min="operator"><Generate /></RequireRole>} />
        <Route path="add" element={<RequireRole min="operator"><Add /></RequireRole>} />
        <Route path="import" element={<RequireRole min="admin"><Import /></RequireRole>} />
        <Route path="users" element={<RequireRole min="admin"><UsersPage /></RequireRole>} />
        <Route path="tokens" element={<RequireRole min="admin"><Tokens /></RequireRole>} />
        <Route path="settings" element={<RequireRole min="admin"><SettingsPage /></RequireRole>} />
        <Route path="*" element={<Navigate to="/" replace />} />
      </Route>
    </Routes>
  );
}
