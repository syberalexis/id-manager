import { Server } from "lucide-react";
import type { ImportModule } from "./types";
import ActiveDirectory from "./ActiveDirectory";

// Registered import modules. Append new sources here.
export const importModules: ImportModule[] = [
  {
    id: "ad",
    name: "Active Directory",
    description: "Importer les comptes d'un annuaire LDAP / AD",
    icon: Server,
    Component: ActiveDirectory,
  },
];
