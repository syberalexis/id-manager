import type { FC } from "react";
import type { LucideIcon } from "lucide-react";

// ImportModule is a self-contained import source (configuration + actions). Add new sources by
// dropping a module here and registering it in registry.ts — nothing else in the app changes.
export interface ImportModule {
  id: string;
  name: string;
  description: string;
  icon: LucideIcon;
  Component: FC;
}
