import { useState } from "react";
import { importModules } from "../imports/registry";
import { PageHeader, Empty } from "../components/ui";

export default function Import() {
  const [activeId, setActiveId] = useState(importModules[0]?.id);
  const active = importModules.find((m) => m.id === activeId) ?? importModules[0];

  return (
    <>
      <PageHeader title="Import" subtitle="Peupler la base depuis une source externe." />

      {!active ? (
        <Empty>Aucun module d'import disponible.</Empty>
      ) : (
        <>
          {importModules.length > 1 && (
            <div className="seg seg-sm import-modules">
              {importModules.map((m) => (
                <button
                  key={m.id}
                  type="button"
                  className={`seg-btn${m.id === active.id ? " active" : ""}`}
                  onClick={() => setActiveId(m.id)}
                >
                  <m.icon size={16} /> {m.name}
                </button>
              ))}
            </div>
          )}

          <section className="card">
            <div className="card-head">
              <h2>
                <active.icon size={18} /> {active.name}
              </h2>
            </div>
            <active.Component />
          </section>
        </>
      )}
    </>
  );
}
