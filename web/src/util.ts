import type { IdentifierType } from "./types";

export function formatDate(iso: string): string {
  return new Date(iso).toLocaleString("fr-FR", {
    dateStyle: "medium",
    timeStyle: "short",
  });
}

export const typeLabels: Record<IdentifierType, string> = {
  NAME_BASED: "Patronymique",
  RANDOM_PATTERN: "Aléatoire",
  MANUAL: "Manuel",
  AD: "Active Directory",
};

export async function copy(text: string): Promise<void> {
  await navigator.clipboard.writeText(text);
}
