/** Label akun admin web dari role aksesnya (D81), mis. "Finance, Presensi & Cuti". */
export function accessRolesLabel(roles: readonly { name: string }[] | undefined): string {
  const names = (roles ?? []).map((r) => r.name);
  return names.length ? names.join(", ") : "SDM";
}
